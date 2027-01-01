package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"thermis-backend/internal/llm"
	"thermis-backend/internal/parser"
	"thermis-backend/internal/redactor"
	"thermis-backend/internal/tools"
	"thermis-backend/internal/types"
)

type EmitFunc func(types.StreamEvent) error

type Agent struct {
	rules    []tools.PlaybookRule
	llm      *llm.Client
	position string
}

func New(rules []tools.PlaybookRule, llmClient *llm.Client) *Agent {
	return &Agent{rules: rules, llm: llmClient}
}

// WithPosition returns a shallow copy of the agent that evaluates position-
// dependent rules for the company's role ("pembayar" or
// "penerima_pembayaran"). Unknown positions leave the base rules intact.
func (a *Agent) WithPosition(posisi string) *Agent {
	cp := *a
	cp.position = strings.ToLower(strings.TrimSpace(posisi))
	return &cp
}

type ReviewOutput struct {
	Clauses        []types.Clause
	Suggestions    []types.Suggestion
	RedactionCount int
	Mode           string
}

func (a *Agent) ReviewFromDocx(ctx context.Context, sessionID, filename string, docxBytes []byte, emit EmitFunc) (*ReviewOutput, error) {
	clauses, err := parser.ParseDocx(docxBytes)
	if err != nil {
		return nil, err
	}
	input := fmt.Sprintf("file=%s (%d bytes)", filename, len(docxBytes))
	return a.run(ctx, sessionID, filename, clauses, input, emit)
}

func (a *Agent) ReviewFromText(ctx context.Context, sessionID, filename, rawText string, emit EmitFunc) (*ReviewOutput, error) {
	var lines []string
	for _, l := range strings.Split(rawText, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			lines = append(lines, t)
		}
	}
	clauses := splitText(lines)
	input := fmt.Sprintf("text (%d chars)", len(rawText))
	return a.run(ctx, sessionID, filename, clauses, input, emit)
}

func splitText(lines []string) []types.Clause {
	var (
		clauses []types.Clause
		heading string
		body    []string
		order   int
	)

	flush := func() {
		if heading == "" && len(body) == 0 {
			return
		}
		order++
		if heading == "" {
			heading = fmt.Sprintf("BAGIAN %d", order)
		}
		clauses = append(clauses, types.Clause{
			ClauseID: fmt.Sprintf("pasal-%d", order),
			Heading:  heading,
			Text:     strings.Join(body, "\n"),
			Order:    order,
		})
		heading, body = "", nil
	}

	for _, line := range lines {
		upper := strings.ToUpper(line)
		if strings.HasPrefix(upper, "PASAL ") || strings.HasPrefix(upper, "ARTICLE ") {
			flush()
			heading = line
			continue
		}
		body = append(body, line)
	}
	flush()
	return clauses
}

func (a *Agent) run(ctx context.Context, sessionID, filename string, clauses []types.Clause, sourceInput string, emit EmitFunc) (*ReviewOutput, error) {
	step := 0
	emitStep := func(tool types.ToolName, status, in, out string) {
		step++
		_ = emit(types.StreamEvent{
			Type: "agent_step",
			Data: types.AgentStep{
				Step:          step,
				ToolName:      tool,
				Status:        status,
				InputSummary:  in,
				OutputSummary: out,
				Timestamp:     types.NowUTC(),
			},
		})
	}

	emitStep(types.ToolBacaKontrak, "done", sourceInput, fmt.Sprintf("%d pasal terbaca", len(clauses)))

	mode := "api_redacted"
	if a.llm.Config().IsLocal() {
		mode = "local"
	}

	red := redactor.NewSession()
	redacted := make([]string, len(clauses))
	matchedIDs := make(map[string]bool)
	for i, c := range clauses {
		redacted[i] = red.Redact(c.Text)
	}

	_ = emit(types.StreamEvent{
		Type: "session",
		Data: map[string]any{
			"session_id":      sessionID,
			"filename":        filename,
			"mode":            mode,
			"model":           a.llm.Config().Model,
			"redaction_count": red.Count(),
			"total_clauses":   len(clauses),
			"posisi_kantor":   a.position,
		},
	})
	emitStep(types.ToolRedaksiLokal, "done", fmt.Sprintf("%d pasal", len(clauses)), fmt.Sprintf("%d entitas disamarkan", red.Count()))

	var suggestions []types.Suggestion
	addSuggestion := func(s types.Suggestion) {
		s.ID = fmt.Sprintf("sug-%03d", len(suggestions)+1)
		s.Status = types.StatusPending
		s.Quote = red.Restore(s.Quote)
		s.Reason = red.Restore(s.Reason)
		s.ProposedText = red.Restore(s.ProposedText)
		suggestions = append(suggestions, s)

		emitStep(types.ToolTulisSaran, "done",
			fmt.Sprintf("rule=%s, clause=%s", s.RuleID, s.ClauseID),
			fmt.Sprintf("%s siap (%s)", s.ID, s.Severity),
		)
		_ = emit(types.StreamEvent{Type: "suggestion", Data: s})
	}

	for i, c := range clauses {
		_ = emit(types.StreamEvent{Type: "clause", Data: c})

		matched := tools.CekPlaybook(c, a.rules, a.position)
		emitStep(types.ToolCekPlaybook, "done", c.ClauseID, fmt.Sprintf("%d aturan cocok", len(matched)))
		for _, rule := range matched {
			matchedIDs[rule.RuleID] = true
		}

		for _, rule := range matched {
			title := rule.Title
			if strings.TrimSpace(title) == "" {
				title = rule.Topic
			}

			in := fmt.Sprintf("rule=%s, clause=%s", rule.RuleID, c.ClauseID)

			switch rule.Mode {
			case "deterministic_days", "deterministic_percent", "deterministic_months":
				res := tools.HitungBatas(c, rule)
				emitStep(types.ToolHitungBatas, "done", in, res.Summary)
				if res.Violated {
					addSuggestion(types.Suggestion{
						ClauseID:     c.ClauseID,
						Quote:        res.Quote,
						RuleID:       rule.RuleID,
						Title:        title,
						Topic:        rule.Topic,
						Reason:       res.Reason,
						ProposedText: rule.ProposedTemplate,
						Severity:     rule.Severity,
						Source:       "deterministic",
						Uncertain:    res.Uncertain,
					})
				} else if !res.Triggered && rule.Mode != "deterministic_months" {
					// The keyword matched but no measurable number was found.
					// Do not stay silent: an undefined period/threshold is itself
					// a risk that a legal officer should verify.
					addSuggestion(types.Suggestion{
						ClauseID:     c.ClauseID,
						Quote:        truncate(c.Text, 120),
						RuleID:       rule.RuleID,
						Title:        title,
						Topic:        rule.Topic,
						Reason:       fmt.Sprintf("Perlu verifikasi manual: aturan %s cocok dengan klausul ini, tetapi angka yang dapat diperiksa tidak ditemukan (%s). Pastikan ambang/angka waktu dinyatakan tegas dan tidak multitafsir.", rule.RuleID, res.Summary),
						ProposedText: rule.ProposedTemplate,
						Severity:     rule.Severity,
						Source:       "deterministic_gap",
						Uncertain:    true,
					})
				}

			case "deterministic_date":
				res := tools.CekTanggal(c)
				emitStep(types.ToolCekTanggal, "done", in, res.Summary)
				if res.Violated {
					addSuggestion(types.Suggestion{
						ClauseID:     c.ClauseID,
						Quote:        strings.Join(res.FoundDates, " ... "),
						RuleID:       rule.RuleID,
						Title:        title,
						Topic:        rule.Topic,
						Reason:       res.Reason,
						ProposedText: rule.ProposedTemplate,
						Severity:     rule.Severity,
						Source:       "deterministic",
						Uncertain:    true,
					})
				} else if len(res.FoundDates) == 0 {
					addSuggestion(types.Suggestion{
						ClauseID:     c.ClauseID,
						Quote:        truncate(c.Text, 120),
						RuleID:       rule.RuleID,
						Title:        title,
						Topic:        rule.Topic,
						Reason:       fmt.Sprintf("Perlu verifikasi manual: aturan %s cocok dengan klausul ini, tetapi tanggal terstruktur tidak ditemukan (%s). Pastikan tanggal berlaku dan berakhir dinyatakan jelas.", rule.RuleID, res.Summary),
						ProposedText: rule.ProposedTemplate,
						Severity:     rule.Severity,
						Source:       "deterministic_gap",
						Uncertain:    true,
					})
				}

			case "llm":
				emitStep(types.ToolCekPlaybook, "running", in, fmt.Sprintf("memeriksa dengan %s...", a.llm.Config().Model))
				sug, err := a.evalWithLLM(ctx, c, redacted[i], rule)
				if err != nil {
					// Never fabricate findings when the LLM is unreachable.
					emitStep(types.ToolCekPlaybook, "error", in, fmt.Sprintf("LLM gagal (%v), ditandai manual", err))
					addSuggestion(types.Suggestion{
						ClauseID:     c.ClauseID,
						Quote:        truncate(c.Text, 120),
						RuleID:       rule.RuleID,
						Title:        title,
						Topic:        rule.Topic,
						Reason:       fmt.Sprintf("Perlu cek manual (%s). LLM tidak merespons.", rule.Description),
						ProposedText: rule.ProposedTemplate,
						Severity:     rule.Severity,
						Source:       "hybrid",
						Uncertain:    true,
					})
					continue
				}
				if sug != nil {
					addSuggestion(*sug)
				}
			}
		}
	}

	// Completeness check: rules marked wajib_ada should be present somewhere
	// in the contract. Presence is detected by keyword matching above; a rule
	// that never matched any clause is reported as a contract-level finding.
	// ClauseID "kontrak" is a sentinel for "not attached to a specific clause".
	missingCount := 0
	for _, baseRule := range a.rules {
		rule := baseRule.ForPosition(a.position)
		if !rule.WajibAda || matchedIDs[rule.RuleID] {
			continue
		}
		title := rule.Title
		if strings.TrimSpace(title) == "" {
			title = rule.Topic
		}
		missingCount++
		addSuggestion(types.Suggestion{
			ClauseID:     "kontrak",
			Quote:        "",
			RuleID:       rule.RuleID,
			Title:        title,
			Topic:        rule.Topic,
			Reason:       fmt.Sprintf("Temuan kelengkapan: klausul wajib tentang %s tidak ditemukan dalam kontrak. %s", rule.Topic, rule.Description),
			ProposedText: rule.ProposedTemplate,
			Severity:     rule.Severity,
			Source:       "missing_clause",
			Uncertain:    true,
		})
	}

	_ = emit(types.StreamEvent{
		Type: "done",
		Data: map[string]any{
			"session_id":        sessionID,
			"total_clauses":     len(clauses),
			"total_suggestions": len(suggestions),
			"missing_count":     missingCount,
			"mode":              mode,
		},
	})

	return &ReviewOutput{
		Clauses:        clauses,
		Suggestions:    suggestions,
		RedactionCount: red.Count(),
		Mode:           mode,
	}, nil
}

type llmVerdict struct {
	Violated     bool   `json:"violated"`
	Quote        string `json:"quote"`
	Reason       string `json:"reason"`
	ProposedText string `json:"proposed_text"`
	Uncertain    bool   `json:"uncertain"`
}

func (a *Agent) evalWithLLM(ctx context.Context, c types.Clause, redactedText string, rule tools.PlaybookRule) (*types.Suggestion, error) {
	sys := "Asisten review kontrak berbasis bukti. Nilai violated=true hanya bila ketentuan PASAL benar-benar bertentangan dengan ATURAN; ketentuan tambahan di luar cakupan ATURAN bukan pelanggaran (misalnya forum sengketa tidak dinilai oleh aturan tentang hukum yang berlaku). Jika PASAL di luar cakupan ATURAN atau ATURAN tidak berlaku untuk hal yang diatur PASAL, set violated=false dan uncertain=false (jangan buat saran). Jika PASAL memang dalam cakupan tetapi ambigu, kurang informasi, atau tidak secara tegas melanggar, set violated=false dan uncertain=true. Jika sifat aturan preferensi_kantor, reason tidak boleh menyebut melanggar undang-undang. quote wajib disalin persis dari PASAL. Jangan mengarang nomor pasal atau putusan. Jawab hanya JSON valid tanpa markdown dengan kunci: violated (bool), quote (kutipan persis), reason (bahasa Indonesia singkat), proposed_text (usulan revisi), uncertain (bool)."
	user := fmt.Sprintf("ATURAN %s (%s): %s\nUSULAN KALIMAT: %s", rule.RuleID, rule.Topic, rule.Description, rule.ProposedTemplate)
	if rule.Sifat != "" {
		user += "\nSIFAT ATURAN: " + rule.Sifat
	}
	if len(rule.DasarHukum) > 0 {
		user += "\nDASAR HUKUM (konteks, jangan mengarang di luar ini): " + strings.Join(rule.DasarHukum, "; ")
	}
	if a.position != "" {
		user += "\nPOSISI KANTOR: " + a.position
	}
	user += fmt.Sprintf("\n\nPASAL (%s):\n%s", c.Heading, redactedText)

	raw, err := a.llm.CompleteJSON(ctx, sys, user)
	if err != nil {
		return nil, err
	}
	clean := stripCodeFence(raw)
	var v llmVerdict
	if err := json.Unmarshal([]byte(clean), &v); err != nil {
		// Some models occasionally wrap the requested object in a one-item
		// array. Accept that harmless variation instead of falling back to a
		// manual-review suggestion for a perfectly valid "not violated" answer.
		var arr []llmVerdict
		if err2 := json.Unmarshal([]byte(clean), &arr); err2 != nil {
			return nil, fmt.Errorf("invalid llm json: %w", err)
		}
		found := false
		for i := range arr {
			if arr[i].Violated || arr[i].Uncertain {
				v = arr[i]
				found = true
				break
			}
		}
		if !found {
			return nil, nil
		}
	} else if !v.Violated && !v.Uncertain {
		return nil, nil
	}
	quote := strings.TrimSpace(v.Quote)
	if quote == "" {
		quote = truncate(redactedText, 120)
	}
	proposed := strings.TrimSpace(v.ProposedText)
	if proposed == "" {
		proposed = rule.ProposedTemplate
	}
	title := rule.Title
	if strings.TrimSpace(title) == "" {
		title = rule.Topic
	}
	return &types.Suggestion{
		ClauseID:     c.ClauseID,
		Quote:        quote,
		RuleID:       rule.RuleID,
		Title:        title,
		Topic:        rule.Topic,
		Reason:       v.Reason,
		ProposedText: proposed,
		Severity:     rule.Severity,
		Source:       "llm",
		Uncertain:    v.Uncertain,
	}, nil
}

func (a *Agent) AskClause(ctx context.Context, clause types.Clause, question, ruleHint string) (string, string, error) {
	red := redactor.NewSession()
	sys := "Asisten kontekstual Thermis. Jawab hanya dari teks pasal dan aturan yang diberikan, jangan mengarang pasal hukum. Balas JSON valid tanpa markdown: answer (bahasa Indonesia singkat), revised_text (string atau kosong)."
	user := fmt.Sprintf("PASAL (%s):\n%s\n\nATURAN: %s\n\nPERTANYAAN: %s",
		clause.Heading, red.Redact(clause.Text), ruleHint, red.Redact(question))

	raw, err := a.llm.CompleteJSON(ctx, sys, user)
	if err != nil {
		return "", "", err
	}
	var resp struct {
		Answer      string `json:"answer"`
		RevisedText string `json:"revised_text"`
	}
	if err := json.Unmarshal([]byte(stripCodeFence(raw)), &resp); err != nil {
		return red.Restore(raw), "", nil
	}
	return red.Restore(resp.Answer), red.Restore(resp.RevisedText), nil
}

func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}
