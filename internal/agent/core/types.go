package core

import (
	"encoding/json"
	"time"
)

type AgentType string

const (
	AgentTypeOrchestrator AgentType = "orchestrator"
	AgentTypeRecon        AgentType = "recon"
	AgentTypeAnalysis     AgentType = "analysis"
	AgentTypeVerification AgentType = "verification"
)

type AgentStatus string

const (
	StatusPending   AgentStatus = "pending"
	StatusRunning   AgentStatus = "running"
	StatusCompleted AgentStatus = "completed"
	StatusFailed    AgentStatus = "failed"
	StatusCancelled AgentStatus = "cancelled"
)

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

type VulnerabilityType string

const (
	VulnSQLInjection            VulnerabilityType = "sql_injection"
	VulnXSS                     VulnerabilityType = "xss"
	VulnCommandInjection        VulnerabilityType = "command_injection"
	VulnPathTraversal           VulnerabilityType = "path_traversal"
	VulnSSRF                    VulnerabilityType = "ssrf"
	VulnXXE                     VulnerabilityType = "xxe"
	VulnInsecureDeserialization VulnerabilityType = "insecure_deserialization"
	VulnHardcodedSecret         VulnerabilityType = "hardcoded_secret"
	VulnWeakCrypto              VulnerabilityType = "weak_crypto"
	VulnAuthBypass              VulnerabilityType = "authentication_bypass"
	VulnAuthzBypass             VulnerabilityType = "authorization_bypass"
	VulnIDOR                    VulnerabilityType = "idor"
)

type AgentConfig struct {
	Name          string
	AgentType     AgentType
	Model         string
	MaxIterations int
	Timeout       time.Duration
	Tools         []string
}

type TaskHandoff struct {
	FromAgent          AgentType              `json:"from_agent"`
	ToAgent            AgentType              `json:"to_agent"`
	Summary            string                 `json:"summary"`
	KeyFindings        []Finding              `json:"key_findings"`
	RecommendedActions []string               `json:"recommended_actions"`
	Context            map[string]interface{} `json:"context"`
	CreatedAt          time.Time              `json:"created_at"`
}

type Finding struct {
	ID                string            `json:"id"`
	Type              VulnerabilityType `json:"type"`
	Severity          Severity          `json:"severity"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	FilePath          string            `json:"file_path"`
	LineStart         int               `json:"line_start"`
	LineEnd           int               `json:"line_end,omitempty"`
	CodeSnippet       string            `json:"code_snippet,omitempty"`
	Confidence        float64           `json:"confidence"`
	NeedsVerification bool              `json:"needs_verification"`
	Verified          bool              `json:"verified"`
	ProofOfConcept    string            `json:"proof_of_concept,omitempty"`
	Suggestion        string            `json:"suggestion"`
	CreatedAt         time.Time         `json:"created_at"`
}

type ProjectInfo struct {
	Structure     map[string]interface{} `json:"structure"`
	Languages     []string               `json:"languages"`
	Frameworks    []string               `json:"frameworks"`
	Databases     []string               `json:"databases"`
	EntryPoints   []EntryPoint           `json:"entry_points"`
	HighRiskAreas []RiskArea             `json:"high_risk_areas"`
}

type EntryPoint struct {
	Type     string `json:"type"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Function string `json:"function,omitempty"`
}

type RiskArea struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	LineEnd  int    `json:"line_end,omitempty"`
	Severity string `json:"severity"`
	Reason   string `json:"reason"`
}

type VerificationResult struct {
	FindingID string `json:"finding_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	POC       string `json:"poc,omitempty"`
	Fixed     bool   `json:"fixed"`
}

type AgentResult struct {
	Success     bool         `json:"success"`
	Data        interface{}  `json:"data,omitempty"`
	Error       string       `json:"error,omitempty"`
	Findings    []Finding    `json:"findings,omitempty"`
	ProjectInfo *ProjectInfo `json:"project_info,omitempty"`
	Stats       *AgentStats  `json:"stats,omitempty"`
	NextAction  string       `json:"next_action,omitempty"`
}

type AgentStats struct {
	Iterations int        `json:"iterations"`
	LLMCalls   int        `json:"llm_calls"`
	ToolCalls  int        `json:"tool_calls"`
	Errors     int        `json:"errors"`
	StartTime  time.Time  `json:"start_time"`
	EndTime    *time.Time `json:"end_time,omitempty"`
}

func NewAgentStats() *AgentStats {
	return &AgentStats{
		StartTime: time.Now(),
	}
}

func (s *AgentStats) Duration() time.Duration {
	if s.EndTime == nil {
		return time.Since(s.StartTime)
	}
	return s.EndTime.Sub(s.StartTime)
}

func (f *Finding) ToJSON() string {
	data, _ := json.Marshal(f)
	return string(data)
}

func (h *TaskHandoff) ToJSON() string {
	data, _ := json.Marshal(h)
	return string(data)
}
