package parser

import (
	"archive/zip"
	"bytes"
	"testing"
)

func buildTestDocx(t *testing.T, bodyXML string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	doc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
		bodyXML + `</w:body></w:document>`
	if _, err := w.Write([]byte(doc)); err != nil {
		t.Fatalf("write xml: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func TestParseDocx_ValidAndSplitRuns(t *testing.T) {
	body := `
		<w:p><w:r><w:t>PERJANJIAN JASA VENDOR</w:t></w:r></w:p>
		<w:p><w:r><w:t>PASAL 1 - RUANG LINGKUP</w:t></w:r></w:p>
		<w:p><w:r><w:t>Penyedia memberi layanan.</w:t></w:r></w:p>
		<w:p><w:r><w:t>PASAL III - PEMBAYARAN</w:t></w:r></w:p>
		<w:p><w:r><w:t>Bayar dalam </w:t></w:r><w:r><w:t>60 (enam puluh) hari kalender.</w:t></w:r></w:p>
	`
	clauses, err := ParseDocx(buildTestDocx(t, body))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(clauses) != 3 {
		t.Fatalf("want 3 clauses, got %d: %+v", len(clauses), clauses)
	}
	if clauses[0].ClauseID != "bagian-1" || clauses[1].ClauseID != "pasal-1" || clauses[2].ClauseID != "pasal-iii" {
		t.Fatalf("unexpected clause IDs: %s, %s, %s", clauses[0].ClauseID, clauses[1].ClauseID, clauses[2].ClauseID)
	}
	want := "Bayar dalam 60 (enam puluh) hari kalender."
	if clauses[2].Text != want {
		t.Fatalf("got %q, want %q", clauses[2].Text, want)
	}
}

func TestParseDocx_EdgeCases(t *testing.T) {
	if _, err := ParseDocx([]byte("not a zip file")); err == nil {
		t.Fatal("expected error for invalid zip")
	}

	// Valid zip without word/document.xml
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("other.txt")
	_, _ = w.Write([]byte("hi"))
	_ = zw.Close()
	if _, err := ParseDocx(buf.Bytes()); err == nil {
		t.Fatal("expected error for missing word/document.xml")
	}

	// Valid docx with no text
	if _, err := ParseDocx(buildTestDocx(t, `<w:p><w:r><w:t>   </w:t></w:r></w:p>`)); err == nil {
		t.Fatal("expected error for empty docx text")
	}
}
