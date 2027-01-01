package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"thermis-backend/internal/agent"
	"thermis-backend/internal/export"
	"thermis-backend/internal/llm"
	"thermis-backend/internal/tools"
	"thermis-backend/internal/types"
)

const (
	maxDocxBytes = 10 << 20 // 10 MB
	maxSessions  = 100
	sessionTTL   = 2 * time.Hour
)

// Restrict to docs.google.com document IDs so user input cannot trigger SSRF.
var gdocsURLRe = regexp.MustCompile(`^https://docs\.google\.com/document/d/([a-zA-Z0-9_\-]{20,})(?:/|$|\?)`)

type reviewSession struct {
	ID          string
	Filename    string
	Clauses     []types.Clause
	Suggestions []types.Suggestion
	AuditLog    []types.AuditLogEntry
	CreatedAt   time.Time
	seq         uint64
}

type server struct {
	mu              sync.RWMutex
	sessions        map[string]*reviewSession
	seq             uint64
	agent           *agent.Agent
	agents          map[string]*agent.Agent
	playbooks       []playbookInfo
	defaultPlaybook string
	llmCfg          llm.Config
}

type playbookInfo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Version     string `json:"version,omitempty"`
	RuleCount   int    `json:"rule_count"`
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func withCORS(next http.Handler) http.Handler {
	origin := strings.TrimSpace(os.Getenv("CORS_ORIGIN"))
	if origin == "" {
		origin = "*"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	mode := "api_redacted"
	if s.llmCfg.IsLocal() {
		mode = "local"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"mode":   mode,
		"model":  s.llmCfg.Model,
	})
}

func (s *server) handlePlaybooks(w http.ResponseWriter, _ *http.Request) {
	books := s.playbooks
	if books == nil {
		books = []playbookInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"default":   s.defaultPlaybook,
		"playbooks": books,
	})
}

// agentFor returns the agent for a playbook id. An empty id means the default
// playbook. When the server was constructed without a playbook registry (as in
// older tests), it falls back to the single legacy agent.
func (s *server) agentFor(id string) (*agent.Agent, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		id = s.defaultPlaybook
	}
	if id == "" || id == s.defaultPlaybook {
		if s.agents != nil {
			if a, ok := s.agents[id]; ok {
				return a, nil
			}
		}
		if s.agent != nil {
			return s.agent, nil
		}
	}
	if s.agents != nil {
		if a, ok := s.agents[id]; ok {
			return a, nil
		}
	}
	if id == "" {
		return nil, fmt.Errorf("playbook belum dikonfigurasi")
	}
	return nil, fmt.Errorf("playbook %q tidak ditemukan", id)
}

func (s *server) storeSession(sess *reviewSession) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, existing := range s.sessions {
		if now.Sub(existing.CreatedAt) > sessionTTL {
			delete(s.sessions, id)
		}
	}
	for len(s.sessions) >= maxSessions {
		var oldestID string
		var oldestSeq uint64
		for id, existing := range s.sessions {
			if oldestID == "" || existing.seq < oldestSeq {
				oldestID = id
				oldestSeq = existing.seq
			}
		}
		delete(s.sessions, oldestID)
	}
	s.seq++
	sess.seq = s.seq
	sess.CreatedAt = now
	s.sessions[sess.ID] = sess
}

func (s *server) streamReview(w http.ResponseWriter, _ *http.Request, filename string, run func(sessionID string, emit agent.EmitFunc) (*agent.ReviewOutput, error)) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming tidak didukung"})
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Encoding", "identity")
	w.Header().Set("X-Accel-Buffering", "no")

	sessionID := newID("sess")
	enc := json.NewEncoder(w)
	emit := func(ev types.StreamEvent) error {
		// Persist session, clauses, and suggestions incrementally so users can
		// accept/edit/reject earlier cards while later LLM calls are still running.
		switch ev.Type {
		case "session":
			s.storeSession(&reviewSession{ID: sessionID, Filename: filename})
		case "clause":
			if c, ok := ev.Data.(types.Clause); ok {
				s.mu.Lock()
				if sess, exists := s.sessions[sessionID]; exists {
					sess.Clauses = append(sess.Clauses, c)
				}
				s.mu.Unlock()
			}
		case "suggestion":
			if sug, ok := ev.Data.(types.Suggestion); ok {
				s.mu.Lock()
				if sess, exists := s.sessions[sessionID]; exists {
					sess.Suggestions = append(sess.Suggestions, sug)
				}
				s.mu.Unlock()
			}
		}
		if err := enc.Encode(ev); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	_, err := run(sessionID, emit)
	if err != nil {
		_ = emit(types.StreamEvent{Type: "error", Data: map[string]string{"message": err.Error()}})
		return
	}
}

func (s *server) handleReviewDocx(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxDocxBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal membaca form upload (maks 10 MB)"})
		return
	}
	playbookID := strings.TrimSpace(r.FormValue("playbook_id"))
	if playbookID == "" {
		playbookID = strings.TrimSpace(r.URL.Query().Get("playbook_id"))
	}
	posisi := strings.TrimSpace(r.FormValue("posisi_kantor"))
	if posisi == "" {
		posisi = strings.TrimSpace(r.URL.Query().Get("posisi_kantor"))
	}
	ag, err := s.agentFor(playbookID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ag = ag.WithPosition(posisi)
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "field file (.docx) wajib diisi"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxDocxBytes))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "gagal membaca isi file"})
		return
	}

	s.streamReview(w, r, header.Filename, func(sessionID string, emit agent.EmitFunc) (*agent.ReviewOutput, error) {
		return ag.ReviewFromDocx(r.Context(), sessionID, header.Filename, data, emit)
	})
}

func (s *server) handleReviewText(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Filename     string `json:"filename"`
		Text         string `json:"text"`
		PlaybookID   string `json:"playbook_id"`
		PosisiKantor string `json:"posisi_kantor"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak valid"})
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text tidak boleh kosong"})
		return
	}
	name := strings.TrimSpace(body.Filename)
	if name == "" {
		name = "input-web.txt"
	}
	ag, err := s.agentFor(body.PlaybookID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ag = ag.WithPosition(body.PosisiKantor)

	s.streamReview(w, r, name, func(sessionID string, emit agent.EmitFunc) (*agent.ReviewOutput, error) {
		return ag.ReviewFromText(r.Context(), sessionID, name, body.Text, emit)
	})
}

func (s *server) handleReviewGDocsURL(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL          string `json:"url"`
		PlaybookID   string `json:"playbook_id"`
		PosisiKantor string `json:"posisi_kantor"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak valid"})
		return
	}
	ag, err := s.agentFor(body.PlaybookID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ag = ag.WithPosition(body.PosisiKantor)
	rawURL := strings.TrimSpace(body.URL)
	m := gdocsURLRe.FindStringSubmatch(rawURL)
	if m == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "URL harus berupa tautan resmi docs.google.com/document/d/<ID>/...",
		})
		return
	}

	docID := m[1]
	exportURL := fmt.Sprintf("https://docs.google.com/document/d/%s/export?format=docx", docID)
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, exportURL, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal membuat request ekspor"})
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "gagal menghubungi Google Docs"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "dokumen tidak dapat diunduh; pastikan akses diset 'Siapa saja yang memiliki link dapat melihat' (hanya untuk data dummy) atau unggah file .docx manual",
		})
		return
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDocxBytes))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "gagal membaca hasil ekspor Google Docs"})
		return
	}
	if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "dokumen tampak masih privat (mengarah ke halaman login); gunakan unggah file .docx manual",
		})
		return
	}

	filename := "gdocs-" + docID[:8] + ".docx"
	s.streamReview(w, r, filename, func(sessionID string, emit agent.EmitFunc) (*agent.ReviewOutput, error) {
		return ag.ReviewFromDocx(r.Context(), sessionID, filename, data, emit)
	})
}

func (s *server) handleDecision(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sugID := r.PathValue("suggestion_id")

	var req types.DecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "payload keputusan tidak valid"})
		return
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "legal_officer"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.sessions[sessionID]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "sesi review tidak ditemukan"})
		return
	}

	idx := -1
	for i := range sess.Suggestions {
		if sess.Suggestions[i].ID == sugID {
			idx = i
			break
		}
	}
	if idx == -1 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "saran tidak ditemukan"})
		return
	}

	applied := false
	switch req.Action {
	case types.ActionAccept:
		final := sess.Suggestions[idx].ProposedText
		sess.Suggestions[idx].Status = types.StatusAccepted
		sess.Suggestions[idx].FinalText = &final
		applied = true
	case types.ActionEdit:
		if req.EditedText == nil || strings.TrimSpace(*req.EditedText) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "edited_text wajib diisi untuk aksi edit"})
			return
		}
		final := strings.TrimSpace(*req.EditedText)
		sess.Suggestions[idx].Status = types.StatusEdited
		sess.Suggestions[idx].FinalText = &final
		applied = true
	case types.ActionReject:
		sess.Suggestions[idx].Status = types.StatusRejected
		sess.Suggestions[idx].FinalText = nil
		applied = false
	case types.ActionUndo:
		sess.Suggestions[idx].Status = types.StatusPending
		sess.Suggestions[idx].FinalText = nil
		applied = false
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "action harus accept, edit, reject, atau undo"})
		return
	}

	note := ""
	if req.Note != nil {
		note = strings.TrimSpace(*req.Note)
	}
	entry := types.AuditLogEntry{
		ID:           newID("aud"),
		SessionID:    sessionID,
		SuggestionID: sugID,
		RuleID:       sess.Suggestions[idx].RuleID,
		Action:       string(req.Action),
		Actor:        actor,
		Note:         note,
		Timestamp:    types.NowUTC(),
	}
	sess.AuditLog = append(sess.AuditLog, entry)

	writeJSON(w, http.StatusOK, types.DecisionResponse{
		Suggestion:     sess.Suggestions[idx],
		AuditEntry:     entry,
		AppliedToDraft: applied,
	})
}

func (s *server) handleAsk(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	var req struct {
		ClauseID string `json:"clause_id"`
		Question string `json:"question"`
		RuleID   string `json:"rule_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "payload ask tidak valid"})
		return
	}
	if strings.TrimSpace(req.Question) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "question wajib diisi"})
		return
	}

	s.mu.RLock()
	sess, ok := s.sessions[sessionID]
	var target *types.Clause
	if ok {
		for i := range sess.Clauses {
			if sess.Clauses[i].ClauseID == req.ClauseID {
				c := sess.Clauses[i]
				target = &c
				break
			}
		}
	}
	s.mu.RUnlock()

	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "sesi tidak ditemukan"})
		return
	}
	if target == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "pasal tidak ditemukan"})
		return
	}

	answer, revised, err := s.agent.AskClause(r.Context(), *target, req.Question, req.RuleID)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "LLM belum tersedia: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"clause_id":    target.ClauseID,
		"answer":       answer,
		"revised_text": revised,
		"disclaimer":   "Draf untuk ditinjau legal officer; perubahan belum diterapkan otomatis.",
	})
}

func (s *server) snapshotSession(sessionID string) (reviewSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sess, ok := s.sessions[sessionID]
	if !ok {
		return reviewSession{}, false
	}
	snap := reviewSession{
		ID:          sess.ID,
		Filename:    sess.Filename,
		Clauses:     append([]types.Clause(nil), sess.Clauses...),
		Suggestions: append([]types.Suggestion(nil), sess.Suggestions...),
		AuditLog:    append([]types.AuditLogEntry(nil), sess.AuditLog...),
		CreatedAt:   sess.CreatedAt,
	}
	return snap, true
}

func (s *server) handleExportMemo(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, ok := s.snapshotSession(sessionID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "sesi tidak ditemukan"})
		return
	}

	summary := map[string]int{"total": len(sess.Suggestions), "accepted": 0, "edited": 0, "rejected": 0, "pending": 0}
	var md strings.Builder
	fmt.Fprintf(&md, "# Memo Review Kontrak — %s\n\n", sess.Filename)
	fmt.Fprintf(&md, "_Draf untuk ditinjau legal officer. Dibuat: %s_\n\n", types.NowUTC())
	md.WriteString("## Daftar Temuan & Keputusan\n\n")

	for _, sug := range sess.Suggestions {
		summary[string(sug.Status)]++
		fmt.Fprintf(&md, "- **%s (%s | %s)** — status: `%s`\n  - Alasan: %s\n",
			sug.ID, sug.RuleID, sug.Severity, sug.Status, sug.Reason)
		if sug.FinalText != nil {
			fmt.Fprintf(&md, "  - Teks disetujui: %s\n", *sug.FinalText)
		}
	}

	writeJSON(w, http.StatusOK, types.ExportMemoResponse{
		SessionID:    sess.ID,
		Filename:     sess.Filename,
		GeneratedAt:  types.NowUTC(),
		Summary:      summary,
		AuditLog:     sess.AuditLog,
		MarkdownMemo: md.String(),
	})
}

func (s *server) handleExportDocx(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session_id")
	sess, ok := s.snapshotSession(sessionID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "sesi tidak ditemukan"})
		return
	}

	data, err := export.BuildDocx("Hasil Review Thermis — "+sess.Filename, sess.Clauses, sess.Suggestions)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", `attachment; filename="thermis-reviewed.docx"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func main() {
	playbookPath := os.Getenv("PLAYBOOK_PATH")
	if playbookPath == "" {
		playbookPath = "playbook.json"
	}
	def, err := tools.LoadPlaybookFile(playbookPath)
	if err != nil {
		log.Fatalf("gagal memuat playbook: %v", err)
	}

	llmCfg := llm.LoadConfigFromEnv()
	llmClient := llm.NewClient(llmCfg)
	agents := make(map[string]*agent.Agent)
	infos := make([]playbookInfo, 0, 2)
	addPlaybook := func(pb tools.Playbook) {
		id := strings.TrimSpace(pb.ID)
		if id == "" || agents[id] != nil {
			log.Printf("playbook %q kosong/duplikat, dilewati", id)
			return
		}
		agents[id] = agent.New(pb.Rules, llmClient)
		infos = append(infos, playbookInfo{
			ID:          id,
			Title:       pb.Title,
			Description: pb.Description,
			Version:     pb.Version,
			RuleCount:   len(pb.Rules),
		})
	}
	addPlaybook(def)

	// Playbook lain dapat diletakkan di PLAYBOOK_DIR (default: playbooks/).
	// Folder ini opsional; kalau tidak ada, playbook default tetap jalan.
	playbookDir := strings.TrimSpace(os.Getenv("PLAYBOOK_DIR"))
	if playbookDir == "" {
		playbookDir = "playbooks"
	}
	entries, dirErr := os.ReadDir(playbookDir)
	if dirErr != nil {
		if os.Getenv("PLAYBOOK_DIR") != "" {
			log.Fatalf("gagal membaca PLAYBOOK_DIR %s: %v", playbookDir, dirErr)
		}
	} else {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
				continue
			}
			p := filepath.Join(playbookDir, entry.Name())
			pb, err := tools.LoadPlaybookFile(p)
			if err != nil {
				log.Fatalf("gagal memuat playbook %s: %v", p, err)
			}
			addPlaybook(pb)
		}
	}

	defaultPlaybook := strings.TrimSpace(os.Getenv("DEFAULT_PLAYBOOK_ID"))
	if defaultPlaybook == "" {
		defaultPlaybook = def.ID
	}
	if agents[defaultPlaybook] == nil {
		log.Fatalf("DEFAULT_PLAYBOOK_ID %q tidak ditemukan", defaultPlaybook)
	}

	srv := &server{
		sessions:        make(map[string]*reviewSession),
		agent:           agents[defaultPlaybook],
		agents:          agents,
		playbooks:       infos,
		defaultPlaybook: defaultPlaybook,
		llmCfg:          llmCfg,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", srv.handleHealth)
	mux.HandleFunc("GET /api/playbooks", srv.handlePlaybooks)
	mux.HandleFunc("POST /api/review", srv.handleReviewDocx)
	mux.HandleFunc("POST /api/review/text", srv.handleReviewText)
	mux.HandleFunc("POST /api/review/gdocs-url", srv.handleReviewGDocsURL)
	mux.HandleFunc("POST /api/sessions/{session_id}/suggestions/{suggestion_id}/decision", srv.handleDecision)
	mux.HandleFunc("POST /api/sessions/{session_id}/ask", srv.handleAsk)
	mux.HandleFunc("GET /api/sessions/{session_id}/export", srv.handleExportMemo)
	mux.HandleFunc("GET /api/sessions/{session_id}/export/docx", srv.handleExportDocx)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s model=%s local=%v playbooks=%d default=%s",
		port, llmCfg.Model, llmCfg.IsLocal(), len(infos), defaultPlaybook)
	if err := http.ListenAndServe(":"+port, withCORS(mux)); err != nil {
		log.Fatal(err)
	}
}
