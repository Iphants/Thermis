package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"thermis-backend/internal/types"
)

// BuildDocx creates a minimal valid .docx with only accepted/edited suggestions applied.
func BuildDocx(title string, clauses []types.Clause, suggestions []types.Suggestion) ([]byte, error) {
	byClause := make(map[string][]types.Suggestion)
	for _, s := range suggestions {
		if s.Status == types.StatusAccepted || s.Status == types.StatusEdited {
			byClause[s.ClauseID] = append(byClause[s.ClauseID], s)
		}
	}

	var body strings.Builder
	writePara(&body, title)
	writePara(&body, "Draf hasil review Thermis (hanya menerapkan saran yang telah disetujui manusia).")
	writePara(&body, "")

	for _, c := range clauses {
		writePara(&body, c.Heading)
		text := c.Text
		for _, s := range byClause[c.ClauseID] {
			if s.FinalText != nil && strings.TrimSpace(*s.FinalText) != "" {
				text = replaceClauseText(text, s.Quote, *s.FinalText, s.RuleID)
			}
		}
		for _, line := range strings.Split(text, "\n") {
			writePara(&body, line)
		}
		writePara(&body, "")
	}

	docXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
		body.String() +
		`<w:sectPr/></w:body></w:document>`

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`</Types>`

	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
		`</Relationships>`

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"[Content_Types].xml": contentTypes,
		"_rels/.rels":         rels,
		"word/document.xml":   docXML,
	}
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, fmt.Errorf("buat entry %s: %w", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			return nil, fmt.Errorf("tulis entry %s: %w", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("tutup zip docx: %w", err)
	}
	return buf.Bytes(), nil
}

func writePara(b *strings.Builder, text string) {
	b.WriteString(`<w:p><w:r><w:t xml:space="preserve">`)
	_ = xml.EscapeText(b, []byte(text))
	b.WriteString(`</w:t></w:r></w:p>`)
}

func replaceClauseText(text, quote, final, ruleID string) string {
	final = strings.TrimSpace(final)
	if final == "" {
		return text
	}
	if quote != "" && strings.Contains(text, quote) && len(final) <= len(quote)*2+20 {
		return strings.Replace(text, quote, final, 1)
	}
	// For PB-10 quotes in the form "date1 ... date2", use the first date.
	target := quote
	if !strings.Contains(text, target) && strings.Contains(quote, " ... ") {
		parts := strings.Split(quote, " ... ")
		if p := strings.TrimSpace(parts[0]); p != "" && strings.Contains(text, p) {
			target = p
		}
	}
	if target != "" {
		if idx := strings.Index(text, target); idx != -1 {
			start, end := sentenceBounds(text, idx, idx+len(target))
			return strings.TrimSpace(text[:start] + final + text[end:])
		}
	}
	return text + "\n[Revisi " + ruleID + " diterapkan]: " + final
}

func sentenceBounds(text string, matchStart, matchEnd int) (int, int) {
	start := 0
	for i := matchStart - 1; i >= 0; i-- {
		if text[i] == '\n' {
			start = i + 1
			break
		}
		if text[i] == '.' && i+1 < len(text) && (text[i+1] == ' ' || text[i+1] == '\t') {
			start = i + 2
			break
		}
	}
	end := len(text)
	for i := matchEnd; i < len(text); i++ {
		if text[i] == '\n' {
			end = i
			break
		}
		if text[i] == '.' && (i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t' || text[i+1] == '\n') {
			end = i + 1
			break
		}
	}
	return start, end
}
