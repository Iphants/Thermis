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
	var clauseSuggestions []types.Suggestion
	for _, s := range out.Suggestions {
		if s.Source != "missing_clause" {
			clauseSuggestions = append(clauseSuggestions, s)
		}
	}
	if len(clauseSuggestions) != 2 {
		t.Fatalf("want 2 clause suggestions (PB-01, PB-03), got %d: %+v", len(clauseSuggestions), clauseSuggestions)
	}
	if !strings.Contains(clauseSuggestions[1].Reason, "PT Maju Jaya") {
		t.Fatalf("expected restored company name, got %q", clauseSuggestions[1].Reason)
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
	var fallback *types.Suggestion
	for i := range out.Suggestions {
		if out.Suggestions[i].RuleID == "PB-03" {
			fallback = &out.Suggestions[i]
			break
		}
	}
	if fallback == nil || !fallback.Uncertain || fallback.Source != "hybrid" {
		t.Fatalf("expected uncertain fallback suggestion for PB-03, got %+v", out.Suggestions)
	}

	// AskClause should return raw plain text gracefully when LLM doesn't return JSON.
	ans, rev, err := ag.AskClause(context.Background(), out.Clauses[0], "apa artinya?", "PB-03")
	if err != nil || ans != "Unlimited liability is bad." || rev != "" {
		t.Fatalf("unexpected AskClause fallback: ans=%q rev=%q err=%v", ans, rev, err)
	}
}

func TestReviewFromText_AmbiguousNumberAndAutoRenewalSynonym(t *testing.T) {
	rules, err := tools.LoadPlaybook("../../playbook.json")
	if err != nil {
		t.Fatal(err)
	}
	// LLM tidak boleh dipanggil untuk dua klausul deterministik ini.
	ag := New(rules, llm.NewClient(llm.Config{BaseURL: "http://127.0.0.1:1/v1", Model: "unused"}))

	out, err := ag.ReviewFromText(context.Background(), "s-gap", "gap.txt",
		"PASAL 1 - PEMBAYARAN\nPembayaran dilakukan segera setelah invoice diterima.\nPASAL 2 - PERPANJANGAN\nPerjanjian akan diperbarui dengan sendirinya tanpa pemberitahuan.",
		func(types.StreamEvent) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	byRule := map[string]types.Suggestion{}
	for _, s := range out.Suggestions {
		byRule[s.RuleID] = s
	}
	pb01, ok := byRule["PB-01"]
	if !ok {
		t.Fatal("expected PB-01 gap suggestion for 'segera' clause")
	}
	if !pb01.Uncertain || pb01.Source != "deterministic_gap" {
		t.Fatalf("expected uncertain deterministic_gap, got %+v", pb01)
	}
	pb04, ok := byRule["PB-04"]
	if !ok {
		t.Fatal("expected PB-04 for 'diperbarui dengan sendirinya'")
	}
	if pb04.Uncertain {
		t.Fatalf("PB-04 synonym should be a direct violation, got %+v", pb04)
	}
}

func TestReviewFromText_MissingClauseCompleteness(t *testing.T) {
	rules, err := tools.LoadPlaybook("../../playbook.json")
	if err != nil {
		t.Fatal(err)
	}
	ag := New(rules, llm.NewClient(llm.Config{BaseURL: "http://127.0.0.1:1/v1", Model: "unused"}))
	out, err := ag.ReviewFromText(context.Background(), "s-missing", "missing.txt",
		"PASAL 1 - KETENTUAN LAIN\nIsi netral tanpa aturan khusus.",
		func(types.StreamEvent) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]types.Suggestion{}
	for _, s := range out.Suggestions {
		if s.Source == "missing_clause" {
			got[s.RuleID] = s
		}
	}
	want := []string{"PB-01", "PB-06", "PB-10", "PB-11", "PB-12"}
	if len(got) != len(want) {
		t.Fatalf("want %d missing-clause findings %v, got %+v", len(want), want, got)
	}
	for _, id := range want {
		s, ok := got[id]
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if s.ClauseID != "kontrak" || s.Quote != "" || !s.Uncertain || s.ProposedText == "" {
			t.Fatalf("unexpected missing-clause suggestion %+v", s)
		}
	}
}

func TestReviewFromText_AcceptsArrayWrappedLLMVerdict(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"[{\"violated\":false,\"quote\":\"\",\"reason\":\"sudah sesuai\",\"proposed_text\":\"\",\"uncertain\":false}]"}}]}`))
	}))
	defer srv.Close()

	rules, err := tools.LoadPlaybook("../../playbook.json")
	if err != nil {
		t.Fatal(err)
	}
	ag := New(rules, llm.NewClient(llm.Config{BaseURL: srv.URL + "/v1", Model: "array-test"})).WithPosition("penerima_pembayaran")
	out, err := ag.ReviewFromText(context.Background(), "s-array", "array.txt",
		"PASAL 5 - Subkontrak dan Pengalihan\nPenyedia berhak memakai subkontraktor untuk layanan non-inti dengan pemberitahuan tertulis. Penyedia tetap bertanggung gugat atas pekerjaan subkontraktor.",
		func(types.StreamEvent) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range out.Suggestions {
		if s.RuleID == "PB-17" {
			t.Fatalf("array-wrapped violated=false must not create a suggestion: %+v", s)
		}
	}
}
