package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"thermis-backend/internal/agent"
	"thermis-backend/internal/llm"
	"thermis-backend/internal/tools"
	"thermis-backend/internal/types"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	rules, err := tools.LoadPlaybook("../playbook.json")
	if err != nil {
		t.Fatalf("load playbook: %v", err)
	}
	cfg := llm.Config{BaseURL: "http://127.0.0.1:1/v1", Model: "offline-test"}
	srv := &server{
		sessions: make(map[string]*reviewSession),
		agent:    agent.New(rules, llm.NewClient(cfg)),
		llmCfg:   cfg,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", srv.handleHealth)
	mux.HandleFunc("POST /api/review", srv.handleReviewDocx)
	mux.HandleFunc("POST /api/review/text", srv.handleReviewText)
	mux.HandleFunc("POST /api/review/gdocs-url", srv.handleReviewGDocsURL)
	mux.HandleFunc("POST /api/sessions/{session_id}/suggestions/{suggestion_id}/decision", srv.handleDecision)
	mux.HandleFunc("POST /api/sessions/{session_id}/ask", srv.handleAsk)
	mux.HandleFunc("GET /api/sessions/{session_id}/export", srv.handleExportMemo)
	mux.HandleFunc("GET /api/sessions/{session_id}/export/docx", srv.handleExportDocx)
	return withCORS(mux)
}

func TestHTTP_SSRFAndValidation(t *testing.T) {
	h := newTestServer(t)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{"health", "GET", "/health", "", http.StatusOK},
		{"cors preflight", "OPTIONS", "/api/review/text", "", http.StatusNoContent},
		{"ssrf evil domain", "POST", "/api/review/gdocs-url", `{"url":"https://evil.example.com/document/d/12345678901234567890123/edit"}`, http.StatusBadRequest},
		{"ssrf http scheme", "POST", "/api/review/gdocs-url", `{"url":"http://docs.google.com/document/d/12345678901234567890123/edit"}`, http.StatusBadRequest},
		{"empty text", "POST", "/api/review/text", `{"text":"   "}`, http.StatusBadRequest},
		{"missing session", "GET", "/api/sessions/nope/export", "", http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestHTTP_ConcurrentStressAndDecisionFlow(t *testing.T) {
	h := newTestServer(t)

	var wg sync.WaitGroup
	errs := make(chan error, 40)

	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			payload := fmt.Sprintf(`{"filename":"c%d.txt","text":"PASAL 1 - PEMBAYARAN\nPembayaran 60 hari kalender.\nPASAL 2 - DENDA\nDenda maksimal 10%%."}`, idx)
			req := httptest.NewRequest("POST", "/api/review/text", strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				errs <- fmt.Errorf("review %d: status=%d", idx, rec.Code)
				return
			}

			var sessionID string
			for _, line := range strings.Split(rec.Body.String(), "\n") {
				if strings.Contains(line, `"type":"session"`) {
					var ev struct {
						Data struct {
							SessionID string `json:"session_id"`
						} `json:"data"`
					}
					if err := json.Unmarshal([]byte(line), &ev); err == nil {
						sessionID = ev.Data.SessionID
					}
				}
			}
			if sessionID == "" {
				errs <- fmt.Errorf("review %d: missing session_id", idx)
				return
			}

			// Edit without text must fail 400
			badEdit := httptest.NewRequest("POST", "/api/sessions/"+sessionID+"/suggestions/sug-001/decision", strings.NewReader(`{"action":"edit"}`))
			badRec := httptest.NewRecorder()
			h.ServeHTTP(badRec, badEdit)
			if badRec.Code != http.StatusBadRequest {
				errs <- fmt.Errorf("bad edit %d: status=%d", idx, badRec.Code)
				return
			}

			// Accept sug-001
			accReq := httptest.NewRequest("POST", "/api/sessions/"+sessionID+"/suggestions/sug-001/decision", strings.NewReader(`{"action":"accept","note":"ok"}`))
			accRec := httptest.NewRecorder()
			h.ServeHTTP(accRec, accReq)
			if accRec.Code != http.StatusOK {
				errs <- fmt.Errorf("accept %d: status=%d", idx, accRec.Code)
				return
			}
			var decResp types.DecisionResponse
			if err := json.Unmarshal(accRec.Body.Bytes(), &decResp); err != nil {
				errs <- fmt.Errorf("decode dec %d: %w", idx, err)
				return
			}
			if !decResp.AppliedToDraft || decResp.Suggestion.Status != types.StatusAccepted {
				errs <- fmt.Errorf("unexpected decision %d: %+v", idx, decResp)
				return
			}

			// Export memo & docx
			memoRec := httptest.NewRecorder()
			h.ServeHTTP(memoRec, httptest.NewRequest("GET", "/api/sessions/"+sessionID+"/export", nil))
			if memoRec.Code != http.StatusOK {
				errs <- fmt.Errorf("export memo %d: status=%d", idx, memoRec.Code)
				return
			}
			docxRec := httptest.NewRecorder()
			h.ServeHTTP(docxRec, httptest.NewRequest("GET", "/api/sessions/"+sessionID+"/export/docx", nil))
			if docxRec.Code != http.StatusOK || !bytes.HasPrefix(docxRec.Body.Bytes(), []byte("PK\x03\x04")) {
				errs <- fmt.Errorf("export docx %d: status=%d len=%d", idx, docxRec.Code, docxRec.Body.Len())
				return
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestStoreSession_BoundsMemory(t *testing.T) {
	srv := &server{sessions: make(map[string]*reviewSession)}
	for i := 0; i < maxSessions+25; i++ {
		srv.storeSession(&reviewSession{ID: fmt.Sprintf("s-%d", i)})
	}
	if len(srv.sessions) != maxSessions {
		t.Fatalf("want capped %d sessions, got %d", maxSessions, len(srv.sessions))
	}
	if _, ok := srv.sessions["s-0"]; ok {
		t.Fatal("expected oldest session s-0 to be evicted")
	}
}

func TestHTTP_UndoDecision(t *testing.T) {
	final := "Revisi yang diterima"
	srv := &server{
		sessions: map[string]*reviewSession{
			"session-1": {
				ID: "session-1",
				Suggestions: []types.Suggestion{{
					ID:        "sug-001",
					RuleID:    "PB-01",
					Status:    types.StatusAccepted,
					FinalText: &final,
				}},
			},
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/sessions/{session_id}/suggestions/{suggestion_id}/decision", srv.handleDecision)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(
		"POST",
		"/api/sessions/session-1/suggestions/sug-001/decision",
		strings.NewReader(`{"action":"undo"}`),
	)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var response types.DecisionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Suggestion.Status != types.StatusPending || response.Suggestion.FinalText != nil || response.AppliedToDraft {
		t.Fatalf("unexpected undo response: %+v", response)
	}
	if response.AuditEntry.Action != string(types.ActionUndo) || len(srv.sessions["session-1"].AuditLog) != 1 {
		t.Fatalf("undo was not audited: %+v", response.AuditEntry)
	}
}

func TestHTTP_DecisionWorksWhileStreaming(t *testing.T) {
	rules, err := tools.LoadPlaybook("../playbook.json")
	if err != nil {
		t.Fatal(err)
	}
	releaseLLM := make(chan struct{})
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-releaseLLM
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"violated\":true,\"quote\":\"tidak terbatas\",\"reason\":\"risiko tinggi\",\"proposed_text\":\"dibatasi nilai kontrak\",\"uncertain\":false}"}}]}`))
	}))
	defer llmSrv.Close()

	cfg := llm.Config{BaseURL: llmSrv.URL + "/v1", Model: "slow-test"}
	srv := &server{
		sessions: make(map[string]*reviewSession),
		agent:    agent.New(rules, llm.NewClient(cfg)),
		llmCfg:   cfg,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/review/text", srv.handleReviewText)
	mux.HandleFunc("POST /api/sessions/{session_id}/suggestions/{suggestion_id}/decision", srv.handleDecision)

	done := make(chan struct{})
	go func() {
		defer close(done)
		payload := `{"filename":"stream.txt","text":"PASAL 1 - PEMBAYARAN\nBayar 60 hari kalender.\nPASAL 2 - TANGGUNG JAWAB\nTanggung jawab tidak terbatas."}`
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/review/text", strings.NewReader(payload)))
	}()

	// Poll briefly until sug-001 is stored while LLM is still blocked.
	var sessionID string
	for i := 0; i < 100 && sessionID == ""; i++ {
		srv.mu.RLock()
		for id, sess := range srv.sessions {
			if len(sess.Suggestions) >= 1 {
				sessionID = id
				break
			}
		}
		srv.mu.RUnlock()
		if sessionID == "" {
			time.Sleep(5 * time.Millisecond)
		}
	}
	if sessionID == "" {
		close(releaseLLM)
		<-done
		t.Fatal("expected session & sug-001 to exist while LLM call is still blocked")
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/sessions/"+sessionID+"/suggestions/sug-001/decision", strings.NewReader(`{"action":"accept"}`)))
	if rec.Code != http.StatusOK {
		close(releaseLLM)
		<-done
		t.Fatalf("decision during stream failed: status=%d body=%s", rec.Code, rec.Body.String())
	}

	close(releaseLLM)
	<-done
}

func TestHTTP_PlaybooksEndpointAndSelectionValidation(t *testing.T) {
	rules, err := tools.LoadPlaybook("../playbook.json")
	if err != nil {
		t.Fatal(err)
	}
	cfg := llm.Config{BaseURL: "http://127.0.0.1:1/v1", Model: "offline-test"}
	a := agent.New(rules, llm.NewClient(cfg))
	srv := &server{
		sessions:        make(map[string]*reviewSession),
		agent:           a,
		agents:          map[string]*agent.Agent{"umum-jasa": a},
		playbooks:       []playbookInfo{{ID: "umum-jasa", Title: "Perjanjian Jasa / Pengadaan Umum", Version: "1.0", RuleCount: len(rules)}},
		defaultPlaybook: "umum-jasa",
		llmCfg:          cfg,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/playbooks", srv.handlePlaybooks)
	mux.HandleFunc("POST /api/review/text", srv.handleReviewText)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/playbooks", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("playbooks endpoint status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got struct {
		Default   string         `json:"default"`
		Playbooks []playbookInfo `json:"playbooks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("playbooks response not JSON: %v", err)
	}
	if got.Default != "umum-jasa" || len(got.Playbooks) != 1 || got.Playbooks[0].RuleCount != len(rules) {
		t.Fatalf("unexpected playbooks response: %+v", got)
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/review/text", strings.NewReader(`{"filename":"x.txt","text":"PASAL 1 - UJI\nIsi uji.","playbook_id":"tidak-ada"}`))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown playbook should be 400, got %d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/api/review/text", strings.NewReader(`{"filename":"x.txt","text":"PASAL 1 - UJI\nIsi uji.","playbook_id":"umum-jasa"}`))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("known playbook should be 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}
