package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientComplete_SuccessAndAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("unexpected auth: %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(Config{BaseURL: srv.URL + "/v1", APIKey: "secret", Model: "test-model"})
	if !c.Config().IsLocal() {
		t.Fatal("expected local=true for httptest server")
	}
	got, err := c.Complete(context.Background(), "sys", "usr")
	if err != nil || got != "ok" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

func TestClientComplete_Errors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"http 500", 500, "boom", "llm status 500"},
		{"bad json", 200, "not-json", "decode response"},
		{"empty choices", 200, `{"choices":[]}`, "empty llm choices"},
		{"api error", 200, `{"error":{"message":"quota exceeded"}}`, "quota exceeded"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c := NewClient(Config{BaseURL: srv.URL, Model: "m"})
			_, err := c.Complete(context.Background(), "sys", "usr")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestConfigIsLocal(t *testing.T) {
	if !(Config{BaseURL: "http://localhost:11434/v1"}).IsLocal() {
		t.Fatal("localhost should be local")
	}
	if (Config{BaseURL: "https://openrouter.ai/api/v1"}).IsLocal() {
		t.Fatal("openrouter should not be local")
	}
}

func TestClientCompleteJSON_SendsResponseFormatAndMaxTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode req: %v", err)
		}
		if req.MaxTokens != 512 {
			t.Errorf("want max_tokens=512, got %d", req.MaxTokens)
		}
		if req.ResponseFormat == nil || req.ResponseFormat.Type != "json_object" {
			t.Errorf("want response_format=json_object, got %+v", req.ResponseFormat)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"ok\":true}"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(Config{BaseURL: srv.URL + "/v1", Model: "m"})
	out, err := c.CompleteJSON(context.Background(), "sys", "usr")
	if err != nil || out != `{"ok":true}` {
		t.Fatalf("got=%q err=%v", out, err)
	}
}

func TestClientComplete_ZDROnlyWhenEnabled(t *testing.T) {
	var sawZDR bool
	var provider map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		sawZDR = req.Provider != nil
		provider = req.Provider
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()

	// Without ZDR the provider field must not be sent.
	plain := NewClient(Config{BaseURL: srv.URL + "/v1", Model: "m"})
	if _, err := plain.Complete(context.Background(), "sys", "usr"); err != nil {
		t.Fatal(err)
	}
	if sawZDR {
		t.Fatal("provider field should be absent when LLM_ZDR is not enabled")
	}

	zdr := NewClient(Config{BaseURL: srv.URL + "/v1", Model: "m", ZDR: true})
	if _, err := zdr.Complete(context.Background(), "sys", "usr"); err != nil {
		t.Fatal(err)
	}
	if !sawZDR || provider["zdr"] != true || provider["data_collection"] != "deny" {
		t.Fatalf("want provider zdr=true & data_collection=deny, got %#v", provider)
	}
}

func TestClientComplete_Retries429(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"overloaded"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(Config{BaseURL: srv.URL + "/v1", Model: "m"})
	out, err := c.Complete(context.Background(), "sys", "usr")
	if err != nil || out != "ok" || attempts != 2 {
		t.Fatalf("want retry then ok; out=%q err=%v attempts=%d", out, err, attempts)
	}
}
