package types

import "time"

type Severity string

const (
	SeverityHigh   Severity = "high"
	SeverityMedium Severity = "medium"
	SeverityLow    Severity = "low"
	SeverityInfo   Severity = "info"
)

type SuggestionStatus string

const (
	StatusPending  SuggestionStatus = "pending"
	StatusAccepted SuggestionStatus = "accepted"
	StatusEdited   SuggestionStatus = "edited"
	StatusRejected SuggestionStatus = "rejected"
)

type DecisionAction string

const (
	ActionAccept DecisionAction = "accept"
	ActionEdit   DecisionAction = "edit"
	ActionReject DecisionAction = "reject"
	ActionUndo   DecisionAction = "undo"
)

type ToolName string

const (
	ToolBacaKontrak  ToolName = "baca_kontrak"
	ToolRedaksiLokal ToolName = "redaksi_lokal"
	ToolCekPlaybook  ToolName = "cek_playbook"
	ToolHitungBatas  ToolName = "hitung_batas"
	ToolCekTanggal   ToolName = "cek_tanggal"
	ToolTulisSaran   ToolName = "tulis_saran"
)

type Clause struct {
	ClauseID string `json:"clause_id"`
	Heading  string `json:"heading"`
	Text     string `json:"text"`
	Order    int    `json:"order"`
}

type Suggestion struct {
	ID           string           `json:"id"`
	ClauseID     string           `json:"clause_id"`
	Quote        string           `json:"quote"`
	RuleID       string           `json:"rule_id"`
	Title        string           `json:"title,omitempty"`
	Topic        string           `json:"topic,omitempty"`
	Reason       string           `json:"reason"`
	ProposedText string           `json:"proposed_text"`
	Severity     Severity         `json:"severity"`
	Status       SuggestionStatus `json:"status"`
	FinalText    *string          `json:"final_text,omitempty"`
	Source       string           `json:"source"`
	Uncertain    bool             `json:"uncertain"`
}

type AgentStep struct {
	Step          int      `json:"step"`
	ToolName      ToolName `json:"tool_name"`
	Status        string   `json:"status"`
	InputSummary  string   `json:"input_summary"`
	OutputSummary string   `json:"output_summary"`
	Timestamp     string   `json:"timestamp"`
}

type StreamEvent struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type DecisionRequest struct {
	Action     DecisionAction `json:"action"`
	EditedText *string        `json:"edited_text,omitempty"`
	Note       *string        `json:"note,omitempty"`
	Actor      string         `json:"actor"`
}

// AuditLogEntry deliberately omits raw contract text.
type AuditLogEntry struct {
	ID           string `json:"id"`
	SessionID    string `json:"session_id"`
	SuggestionID string `json:"suggestion_id"`
	RuleID       string `json:"rule_id"`
	Action       string `json:"action"`
	Actor        string `json:"actor"`
	Note         string `json:"note,omitempty"`
	Timestamp    string `json:"timestamp"`
}

type DecisionResponse struct {
	Suggestion     Suggestion    `json:"suggestion"`
	AuditEntry     AuditLogEntry `json:"audit_entry"`
	AppliedToDraft bool          `json:"applied_to_draft"`
}

type ExportMemoResponse struct {
	SessionID    string          `json:"session_id"`
	Filename     string          `json:"filename"`
	GeneratedAt  string          `json:"generated_at"`
	Summary      map[string]int  `json:"summary"`
	AuditLog     []AuditLogEntry `json:"audit_log"`
	MarkdownMemo string          `json:"markdown_memo"`
}

func NowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}
