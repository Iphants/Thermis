package parser

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"thermis-backend/internal/types"
)

var (
	pasalHeadingRe = regexp.MustCompile(`(?i)^(pasal|article)\s+(\d+|[ivxlcdm]+)\b.*$`)
	babHeadingRe   = regexp.MustCompile(`(?i)^bab\s+(\d+|[ivxlcdm]+)\b.*$`)
)

func ExtractParagraphs(docxBytes []byte) ([]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(docxBytes), int64(len(docxBytes)))
	if err != nil {
		return nil, fmt.Errorf("invalid docx zip: %w", err)
	}

	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return nil, errors.New("word/document.xml not found")
	}

	rc, err := docFile.Open()
	if err != nil {
		return nil, fmt.Errorf("open document.xml: %w", err)
	}
	defer rc.Close()

	dec := xml.NewDecoder(rc)
	var (
		paragraphs []string
		cur        strings.Builder
		inPara     bool
		inText     bool
	)

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse document.xml: %w", err)
		}

		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "p":
				inPara = true
				cur.Reset()
			case "t":
				inText = inPara
			case "tab":
				if inPara {
					cur.WriteByte(' ')
				}
			case "br":
				if inPara {
					cur.WriteByte('\n')
				}
			}
		case xml.CharData:
			if inPara && inText {
				cur.Write(el)
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "t":
				inText = false
			case "p":
				if text := strings.TrimSpace(cur.String()); inPara && text != "" {
					paragraphs = append(paragraphs, text)
				}
				inPara = false
			}
		}
	}

	return paragraphs, nil
}

func ParseDocx(docxBytes []byte) ([]types.Clause, error) {
	paragraphs, err := ExtractParagraphs(docxBytes)
	if err != nil {
		return nil, err
	}
	if len(paragraphs) == 0 {
		return nil, errors.New("docx contains no readable text")
	}

	var (
		clauses []types.Clause
		heading string
		id      string
		lines   []string
		order   int
	)

	flush := func() {
		if len(lines) == 0 && heading == "" {
			return
		}
		order++
		if id == "" {
			id = fmt.Sprintf("bagian-%d", order)
		}
		if heading == "" {
			heading = "PEMBUKAAN / IDENTITAS"
		}
		clauses = append(clauses, types.Clause{
			ClauseID: id,
			Heading:  heading,
			Text:     strings.Join(lines, "\n"),
			Order:    order,
		})
		heading, id, lines = "", "", nil
	}

	for _, p := range paragraphs {
		if m := pasalHeadingRe.FindStringSubmatch(p); m != nil {
			flush()
			num := strings.ToLower(m[2])
			if n, err := strconv.Atoi(num); err == nil {
				id = fmt.Sprintf("pasal-%d", n)
			} else {
				id = fmt.Sprintf("pasal-%s", num)
			}
			heading = p
			continue
		}
		if babHeadingRe.MatchString(p) {
			flush()
			heading = p
			id = fmt.Sprintf("bab-%d", order+1)
			continue
		}
		lines = append(lines, p)
	}
	flush()
	return clauses, nil
}
