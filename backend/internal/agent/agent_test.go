package agent

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"thermis-backend/internal/export"
	"thermis-backend/internal/llm"
	"thermis-backend/internal/tools"
	"thermis-backend/internal/types"
)

func TestReviewFromDocx_RedactsAndRestores(t *testing.T) {
	var leaked bool
	var sawPlaceholder bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body := string(b)
		if strings.Contains(body, "PT Maju Jaya") || strings.Contains(body, "legal@majujaya.co.id") {
			leaked = true
		}
		if strings.Contains(body, "[PIHAK_") {
			sawPlaceholder = true
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"violated\":true,\"quote\":\"tanggung jawab tidak terbatas\",\"reason\":\"[PIHAK_1] menanggung risiko penuh.\",\"proposed_text\":\"Tanggung jawab dibatasi nilai kontrak.\",\"uncertain\":false}"}}]}`))
	}))
	defer srv.Close()

	rules, err := tools.LoadPlaybook("../../playbook.json")
	if err != nil {
		t.Fatal(err)
	}
	ag := New(rules, llm.NewClient(llm.Config{BaseURL: srv.URL + "/v1", Model: "local-test"}))

	docxBytes, err := export.BuildDocx("Dummy", []types.Clause{
		{ClauseID: "pasal-1", Heading: "PASAL 1 - PIHAK", Text: "PT Maju Jaya email legal@majujaya.co.id.", Order: 1},
		{ClauseID: "pasal-2", Heading: "PASAL 2 - PEMBAYARAN", Text: "Pembayaran paling lambat 60 hari kalender.", Order: 2},
		{ClauseID: "pasal-3", Heading: "PASAL 3 - TANGGUNG JAWAB", Text: "PT Maju Jaya menanggung tanggung jawab tidak terbatas.", Order: 3},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	out, err := ag.ReviewFromDocx(context.Background(), "s1", "dummy.docx", docxBytes, func(types.StreamEvent) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if leaked {
		t.Fatal("sensitive data leaked to LLM request")
	}
	if !sawPlaceholder {
		t.Fatal("expected redacted placeholder in LLM request")
	}
	if len(out.Suggestions) != 2 {
		t.Fatalf("want 2 suggestions (PB-01, PB-03), got %d: %+v", len(out.Suggestions), out.Suggestions)
	}
	if !strings.Contains(out.Suggestions[1].Reason, "PT Maju Jaya") {
		t.Fatalf("expected restored company name, got %q", out.Suggestions[1].Reason)
	}
}

func TestReviewFromText_LLMGarbageFallsBackHonesty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Simulate a translation fine-tune replying with plain non-JSON text
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Unlimited liability is bad."}}]}`))
	}))
	defer srv.Close()

	rules, err := tools.LoadPlaybook("../../playbook.json")
	if err != nil {
		t.Fatal(err)
	}
	ag := New(rules, llm.NewClient(llm.Config{BaseURL: srv.URL + "/v1", Model: "tl-12b-d1"}))

	out, err := ag.ReviewFromText(context.Background(), "s2", "test.txt", "PASAL 1 - TANGGUNG JAWAB\nTanggung jawab tidak terbatas.", func(types.StreamEvent) error { return nil })
	if err != nil {
		t.Fatalf("should not crash on garbage LLM reply: %v", err)
	}
	if len(out.Suggestions) != 1 || !out.Suggestions[0].Uncertain {
		t.Fatalf("expected uncertain fallback suggestion, got %+v", out.Suggestions)
	}

	// AskClause should return raw plain text gracefully when LLM doesn't return JSON.
	ans, rev, err := ag.AskClause(context.Background(), out.Clauses[0], "apa artinya?", "PB-03")
	if err != nil || ans != "Unlimited liability is bad." || rev != "" {
		t.Fatalf("unexpected AskClause fallback: ans=%q rev=%q err=%v", ans, rev, err)
	}
}
