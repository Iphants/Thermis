package redactor

import (
	"fmt"
	"regexp"
	"strings"
)

type rule struct {
	prefix string
	re     *regexp.Regexp
}

// Order matters: match specific IDs before broader PT/CV company patterns.
var defaultRules = []rule{
	{"NPWP", regexp.MustCompile(`\b\d{2}\.\d{3}\.\d{3}\.\d-\d{3}\.\d{3}\b`)},
	{"EMAIL", regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)},
	{"TELP", regexp.MustCompile(`(?:\+62|62|0)8[0-9]{1,2}[\-\s]?[0-9]{3,4}[\-\s]?[0-9]{3,5}\b`)},
	{"REKENING", regexp.MustCompile(`\b\d{10,16}\b`)},
	{"PIHAK", regexp.MustCompile(`\b(?:PT|CV)\.?\s+[A-Z][A-Za-z0-9&\-]*(?:\s+[A-Z][A-Za-z0-9&\-]*){0,4}`)},
}

// Session keeps placeholder mappings in memory only for the lifetime of a review.
type Session struct {
	toPlaceholder map[string]string
	toOriginal    map[string]string
	counters      map[string]int
}

func NewSession() *Session {
	return &Session{
		toPlaceholder: make(map[string]string),
		toOriginal:    make(map[string]string),
		counters:      make(map[string]int),
	}
}

func (s *Session) Redact(text string) string {
	out := text
	for _, r := range defaultRules {
		out = r.re.ReplaceAllStringFunc(out, func(match string) string {
			clean := strings.TrimSpace(match)
			if ph, ok := s.toPlaceholder[clean]; ok {
				return ph
			}
			s.counters[r.prefix]++
			ph := fmt.Sprintf("[%s_%d]", r.prefix, s.counters[r.prefix])
			s.toPlaceholder[clean] = ph
			s.toOriginal[ph] = clean
			return ph
		})
	}
	return out
}

func (s *Session) Restore(text string) string {
	out := text
	for ph, orig := range s.toOriginal {
		out = strings.ReplaceAll(out, ph, orig)
	}
	return out
}

func (s *Session) Count() int {
	return len(s.toOriginal)
}
