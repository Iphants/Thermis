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
				final := strings.TrimSpace(*s.FinalText)
				// Only splice inline when the replacement is short enough to fit in place;
				// full-sentence templates replace cleanly as a marked revision block.
				if s.Quote != "" && strings.Contains(text, s.Quote) && len(final) <= len(s.Quote)*2+20 {
					text = strings.Replace(text, s.Quote, final, 1)
				} else {
					text = text + "\n[Revisi " + s.RuleID + " diterapkan]: " + final
				}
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
