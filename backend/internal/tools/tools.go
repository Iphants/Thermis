package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"thermis-backend/internal/types"
)

type PlaybookRule struct {
	RuleID           string                     `json:"rule_id"`
	Title            string                     `json:"title,omitempty"`
	Topic            string                     `json:"topic"`
	Mode             string                     `json:"mode"`
	Keywords         []string                   `json:"keywords"`
	MaxDays          *int                       `json:"max_days,omitempty"`
	MinDays          *int                       `json:"min_days,omitempty"`
	MaxPercent       *float64                   `json:"max_percent,omitempty"`
	MaxMonths        *int                       `json:"max_months,omitempty"`
	DayBasis         string                     `json:"day_basis,omitempty"`
	Severity         types.Severity             `json:"severity"`
	Description      string                     `json:"description"`
	ProposedTemplate string                     `json:"proposed_template"`
	Sifat            string                     `json:"sifat,omitempty"`
	DasarHukum       []string                   `json:"dasar_hukum,omitempty"`
	VarianPosisi     map[string]PositionVariant `json:"varian_posisi,omitempty"`
	WajibAda         bool                       `json:"wajib_ada,omitempty"`
}

// PositionVariant overrides a rule for a specific company position
// ("pembayar" = kantor ditagih, "penerima_pembayaran" = kantor menagih).
// Numeric fields replace the base rule's thresholds; nil clears that threshold.
type PositionVariant struct {
	MaxDays          *int           `json:"max_days,omitempty"`
	MinDays          *int           `json:"min_days,omitempty"`
	MaxPercent       *float64       `json:"max_percent,omitempty"`
	MaxMonths        *int           `json:"max_months,omitempty"`
	DayBasis         string         `json:"day_basis,omitempty"`
	Severity         types.Severity `json:"severity,omitempty"`
	Description      string         `json:"description,omitempty"`
	ProposedTemplate string         `json:"proposed_template,omitempty"`
}

// ForPosition resolves the rule for the company's position. Unknown or empty
// positions return the base rule unchanged (backward-compatible).
func (r PlaybookRule) ForPosition(posisi string) PlaybookRule {
	posisi = strings.ToLower(strings.TrimSpace(posisi))
	if posisi == "" || len(r.VarianPosisi) == 0 {
		return r
	}
	v, ok := r.VarianPosisi[posisi]
	if !ok {
		return r
	}
	out := r
	out.MaxDays = v.MaxDays
	out.MinDays = v.MinDays
	out.MaxPercent = v.MaxPercent
	out.MaxMonths = v.MaxMonths
	if strings.TrimSpace(v.DayBasis) != "" {
		out.DayBasis = v.DayBasis
	}
	if v.Severity != "" {
		out.Severity = v.Severity
	}
	if strings.TrimSpace(v.Description) != "" {
		out.Description = v.Description
	}
	if strings.TrimSpace(v.ProposedTemplate) != "" {
		out.ProposedTemplate = v.ProposedTemplate
	}
	return out
}

// Playbook is the envelope for a named, customisable rule set.
// A bare JSON array of rules is still accepted for backward compatibility.
type Playbook struct {
	ID          string         `json:"id"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description,omitempty"`
	Version     string         `json:"version,omitempty"`
	Rules       []PlaybookRule `json:"rules"`
}

type LimitResult struct {
	Triggered bool   `json:"triggered"`
	Violated  bool   `json:"violated"`
	Uncertain bool   `json:"uncertain,omitempty"`
	Quote     string `json:"quote"`
	Summary   string `json:"summary"`
	Reason    string `json:"reason"`
}

type DateCheckResult struct {
	FoundDates []string `json:"found_dates"`
	Violated   bool     `json:"violated"`
	Summary    string   `json:"summary"`
	Reason     string   `json:"reason"`
}

var (
	daysRe      = regexp.MustCompile(`(?i)(\d{1,3})\s*(?:\([^)]*\)\s*)?hari(?:\s+(kerja|kalender))?`)
	monthsRe    = regexp.MustCompile(`(?i)(\d{1,2})\s*(?:\([^)]*\)\s*)?bulan`)
	percentRe   = regexp.MustCompile(`(\d{1,3}(?:[.,]\d+)?)\s*%`)
	isoDateRe   = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)
	dmyDateRe   = regexp.MustCompile(`\b(\d{1,2})[/\-](\d{1,2})[/\-](\d{4})\b`)
	idDateRe    = regexp.MustCompile(`(?i)\b(\d{1,2})\s+(januari|februari|maret|april|mei|juni|juli|agustus|september|oktober|november|desember)\s+(\d{4})\b`)
	perDayRe    = regexp.MustCompile(`(?i)(?:per\s*hari|setiap\s*hari|/hari|perhari)`)
	capWordRe   = regexp.MustCompile(`(?i)(?:maksimal|maksimum|paling\s+tinggi|batas\s+maks|plafon|tidak\s+melebihi)`)
	idMonthsMap = map[string]time.Month{
		"januari": time.January, "februari": time.February, "maret": time.March,
		"april": time.April, "mei": time.May, "juni": time.June,
		"juli": time.July, "agustus": time.August, "september": time.September,
		"oktober": time.October, "november": time.November, "desember": time.December,
	}
)

func LoadPlaybook(path string) ([]PlaybookRule, error) {
	pb, err := LoadPlaybookFile(path)
	if err != nil {
		return nil, err
	}
	return pb.Rules, nil
}

// LoadPlaybookFile accepts either the named-playbook envelope
// ({"id","title","description","version","rules":[...]}) or the legacy bare
// array. Missing id/title is derived from the file name.
func LoadPlaybookFile(path string) (Playbook, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Playbook{}, fmt.Errorf("read playbook %s: %w", path, err)
	}
	var pb Playbook
	if strings.HasPrefix(strings.TrimSpace(string(data)), "[") {
		if err := json.Unmarshal(data, &pb.Rules); err != nil {
			return Playbook{}, fmt.Errorf("parse playbook %s: %w", path, err)
		}
	} else {
		if err := json.Unmarshal(data, &pb); err != nil {
			return Playbook{}, fmt.Errorf("parse playbook %s: %w", path, err)
		}
	}
	if strings.TrimSpace(pb.ID) == "" {
		base := filepath.Base(path)
		pb.ID = strings.TrimSuffix(base, filepath.Ext(base))
	}
	if strings.TrimSpace(pb.Title) == "" {
		pb.Title = pb.ID
	}
	if pb.Rules == nil {
		pb.Rules = []PlaybookRule{}
	}
	return pb, nil
}

// CekPlaybook matches keywords and resolves each rule for the company
// position when provided. Existing callers passing only two arguments keep
// working with the base rules.
func CekPlaybook(clause types.Clause, rules []PlaybookRule, posisi ...string) []PlaybookRule {
	pos := ""
	if len(posisi) > 0 {
		pos = posisi[0]
	}
	text := strings.ToLower(clause.Heading + " " + clause.Text)
	var matched []PlaybookRule
	for _, r := range rules {
		for _, kw := range r.Keywords {
			if strings.Contains(text, strings.ToLower(kw)) {
				matched = append(matched, r.ForPosition(pos))
				break
			}
		}
	}
	return matched
}

func HitungBatas(clause types.Clause, rule PlaybookRule) LimitResult {
	switch rule.Mode {
	case "deterministic_days":
		return checkDays(clause.Text, rule)
	case "deterministic_percent":
		return checkPercent(clause.Text, rule)
	case "deterministic_months":
		return checkAutoRenewal(clause.Text, rule)
	default:
		return LimitResult{Summary: "diteruskan ke LLM"}
	}
}

func checkDays(text string, rule PlaybookRule) LimitResult {
	m := daysRe.FindStringSubmatch(text)
	if m == nil {
		return LimitResult{Summary: "angka hari tidak ditemukan"}
	}
	val, err := strconv.Atoi(m[1])
	if err != nil {
		return LimitResult{Summary: "angka hari tidak terbaca"}
	}
	basis := "kalender"
	if len(m) > 2 && strings.ToLower(m[2]) != "" {
		basis = strings.ToLower(m[2])
	}
	want := strings.ToLower(strings.TrimSpace(rule.DayBasis))
	if want != "" && basis != want {
		return LimitResult{
			Triggered: true,
			Violated:  true,
			Uncertain: true,
			Quote:     m[0],
			Summary:   fmt.Sprintf("basis hari %s, preferensi hari %s", basis, want),
			Reason:    fmt.Sprintf("Klausul memakai hitungan hari %s, sedangkan preferensi kantor adalah hari %s. Perlu verifikasi dampaknya. %s", basis, want, rule.Description),
		}
	}
	if rule.MaxDays != nil && val > *rule.MaxDays {
		return LimitResult{
			Triggered: true,
			Violated:  true,
			Quote:     m[0],
			Summary:   fmt.Sprintf("max_days=%d dilanggar (%d hari)", *rule.MaxDays, val),
			Reason:    fmt.Sprintf("Termin %d hari melebihi batas %d hari. %s", val, *rule.MaxDays, rule.Description),
		}
	}
	if rule.MinDays != nil && val < *rule.MinDays {
		return LimitResult{
			Triggered: true,
			Violated:  true,
			Quote:     m[0],
			Summary:   fmt.Sprintf("min_days=%d dilanggar (%d hari)", *rule.MinDays, val),
			Reason:    fmt.Sprintf("Pemberitahuan %d hari kurang dari minimum %d hari. %s", val, *rule.MinDays, rule.Description),
		}
	}
	return LimitResult{
		Triggered: true,
		Violated:  false,
		Quote:     m[0],
		Summary:   fmt.Sprintf("sesuai batas (%d hari)", val),
	}
}

func checkPercent(text string, rule PlaybookRule) LimitResult {
	matches := percentRe.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return LimitResult{Summary: "angka persen tidak ditemukan"}
	}
	// Check the largest percentage so caps like "1% per day, max 10%" don't slip through.
	var maxVal float64
	var maxQuote string
	for _, m := range matches {
		val, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
		if err != nil {
			continue
		}
		if val > maxVal {
			maxVal = val
			maxQuote = m[0]
		}
	}
	if rule.MaxPercent != nil && maxVal > *rule.MaxPercent {
		return LimitResult{
			Triggered: true,
			Violated:  true,
			Quote:     maxQuote,
			Summary:   fmt.Sprintf("max_percent=%.1f%% dilanggar (%.1f%%)", *rule.MaxPercent, maxVal),
			Reason:    fmt.Sprintf("Persentase %.1f%% melebihi batas %.1f%%. %s", maxVal, *rule.MaxPercent, rule.Description),
		}
	}
	// Daily penalty without an explicit cap can grow unbounded past playbook limits.
	if perDayRe.MatchString(text) && !capWordRe.MatchString(text) {
		return LimitResult{
			Triggered: true,
			Violated:  true,
			Quote:     maxQuote,
			Summary:   fmt.Sprintf("denda harian %.1f%% tanpa batas maksimum", maxVal),
			Reason:    fmt.Sprintf("Klausul mengenakan denda %.1f%% per hari tanpa plafon maksimum. %s", maxVal, rule.Description),
		}
	}
	return LimitResult{
		Triggered: true,
		Violated:  false,
		Quote:     maxQuote,
		Summary:   fmt.Sprintf("sesuai batas (%.1f%%)", maxVal),
	}
}

func checkAutoRenewal(text string, rule PlaybookRule) LimitResult {
	lower := strings.ToLower(text)
	if rule.MaxMonths == nil || *rule.MaxMonths != 0 {
		return LimitResult{Summary: "tidak ada pelanggaran auto-renewal"}
	}
	phrases := []string{
		"perpanjangan otomatis",
		"diperpanjang secara otomatis",
		"diperpanjang dengan sendirinya",
		"diperpanjang otomatis",
		"diperbarui dengan sendirinya",
		"diperbarui otomatis",
		"diperbaharui otomatis",
		"diperbaharui secara otomatis",
		"auto-renewal",
	}
	found := ""
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			found = p
			break
		}
	}
	if found == "" {
		return LimitResult{Summary: "tidak ada pelanggaran auto-renewal"}
	}
	quote := found
	if m := monthsRe.FindStringSubmatch(text); m != nil {
		quote = m[0]
	}
	return LimitResult{
		Triggered: true,
		Violated:  true,
		Quote:     quote,
		Summary:   "klausul perpanjangan otomatis ditemukan",
		Reason:    rule.Description,
	}
}

func CekTanggal(clause types.Clause) DateCheckResult {
	var parsed []time.Time
	var labels []string

	for _, m := range isoDateRe.FindAllString(clause.Text, -1) {
		if t, err := time.Parse("2006-01-02", m); err == nil {
			parsed = append(parsed, t)
			labels = append(labels, m)
		}
	}
	for _, m := range dmyDateRe.FindAllStringSubmatch(clause.Text, -1) {
		norm := fmt.Sprintf("%s/%s/%s", m[1], m[2], m[3])
		if t, err := time.Parse("2/1/2006", norm); err == nil {
			parsed = append(parsed, t)
			labels = append(labels, m[0])
		}
	}
	for _, m := range idDateRe.FindAllStringSubmatch(clause.Text, -1) {
		day, err := strconv.Atoi(m[1])
		year, err2 := strconv.Atoi(m[3])
		month, ok := idMonthsMap[strings.ToLower(m[2])]
		if err == nil && err2 == nil && ok {
			parsed = append(parsed, time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
			labels = append(labels, m[0])
		}
	}

	if len(parsed) == 0 {
		return DateCheckResult{Summary: "tanggal terstruktur tidak ditemukan"}
	}
	if len(parsed) >= 2 && parsed[1].Before(parsed[0]) {
		return DateCheckResult{
			FoundDates: labels,
			Violated:   true,
			Summary:    fmt.Sprintf("urutan tanggal terbalik (%s < %s)", labels[1], labels[0]),
			Reason:     fmt.Sprintf("Tanggal kedua (%s) mendahului tanggal pertama (%s).", labels[1], labels[0]),
		}
	}
	return DateCheckResult{
		FoundDates: labels,
		Violated:   false,
		Summary:    fmt.Sprintf("%d tanggal valid (%s)", len(labels), strings.Join(labels, ", ")),
	}
}
