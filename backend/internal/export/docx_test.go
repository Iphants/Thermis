package export

import (
	"strings"
	"testing"

	"thermis-backend/internal/parser"
	"thermis-backend/internal/types"
)

func TestBuildDocx_AppliesOnlyApprovedAndEscapesXML(t *testing.T) {
	accepted := "30 (tiga puluh) hari"
	rejected := "SHOULD_NOT_APPEAR"
	clauses := []types.Clause{
		{ClauseID: "pasal-1", Heading: "PASAL 1 - A & B", Text: "Bayar dalam 60 hari untuk nilai < 100.", Order: 1},
		{ClauseID: "pasal-2", Heading: "PASAL 2 - LAIN", Text: "Teks asli tetap.", Order: 2},
	}
	sugs := []types.Suggestion{
		{ID: "sug-1", ClauseID: "pasal-1", Quote: "60 hari", RuleID: "PB-01", Status: types.StatusAccepted, FinalText: &accepted},
		{ID: "sug-2", ClauseID: "pasal-2", Quote: "Teks asli", RuleID: "PB-02", Status: types.StatusRejected, FinalText: &rejected},
	}

	raw, err := BuildDocx("Judul <Test> & Review", clauses, sugs)
	if err != nil {
		t.Fatalf("BuildDocx failed: %v", err)
	}
	parsed, err := parser.ParseDocx(raw)
	if err != nil {
		t.Fatalf("re-parse failed: %v", err)
	}
	joined := ""
	for _, c := range parsed {
		joined += c.Heading + "\n" + c.Text + "\n"
	}
	if !strings.Contains(joined, "30 (tiga puluh) hari") {
		t.Fatalf("accepted suggestion missing: %s", joined)
	}
	if strings.Contains(joined, "SHOULD_NOT_APPEAR") {
		t.Fatalf("rejected suggestion leaked: %s", joined)
	}
	if !strings.Contains(joined, "A & B") || !strings.Contains(joined, "< 100") {
		t.Fatalf("XML unescape mismatch: %s", joined)
	}

	// Full-sentence replacement for a short fragment quote must not splice mid-sentence.
	longFix := "Denda keterlambatan dibatasi maksimal 5% dari nilai pekerjaan."
	raw2, err := BuildDocx("Test", []types.Clause{
		{ClauseID: "p1", Heading: "PASAL 4", Text: "Denda sebesar 0,5% dari Nilai Kontrak per hari.", Order: 1},
	}, []types.Suggestion{
		{ID: "s1", ClauseID: "p1", Quote: "0,5%", RuleID: "PB-02", Status: types.StatusAccepted, FinalText: &longFix},
	})
	if err != nil {
		t.Fatalf("BuildDocx splice test failed: %v", err)
	}
	parsed2, err := parser.ParseDocx(raw2)
	if err != nil {
		t.Fatalf("re-parse splice test failed: %v", err)
	}
	if strings.Contains(parsed2[1].Text, "sebesar Denda") {
		t.Fatalf("mid-sentence splice bug still present: %q", parsed2[1].Text)
	}
	if parsed2[1].Text != longFix {
		t.Fatalf("expected containing sentence to be replaced, got %q", parsed2[1].Text)
	}
}

func TestReplaceClauseText_DateQuoteUsesFirstDate(t *testing.T) {
	got := replaceClauseText(
		"Perjanjian berlaku sejak 1 Januari 2025 sampai 31 Desember 2025. Ketentuan lain tetap.",
		"1 Januari 2025 ... 31 Desember 2025",
		"Perjanjian berlaku selama satu tahun.",
		"PB-10",
	)
	want := "Perjanjian berlaku selama satu tahun. Ketentuan lain tetap."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestReplaceClauseText_SkipsDotsInsideRupiahAmount(t *testing.T) {
	got := replaceClauseText(
		"Pembayaran dilakukan paling lambat 60 hari sebesar Rp 50.000.000 setelah tagihan diterima. Bukti pembayaran dikirim melalui surel.",
		"60 hari",
		"Pembayaran dilakukan paling lambat 30 (tiga puluh) hari kalender setelah invoice lengkap dan benar diterima.",
		"PB-01",
	)
	want := "Pembayaran dilakukan paling lambat 30 (tiga puluh) hari kalender setelah invoice lengkap dan benar diterima. Bukti pembayaran dikirim melalui surel."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
