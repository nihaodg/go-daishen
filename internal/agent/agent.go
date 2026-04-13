package agent

import (
	agentagents "deepaudit-go/internal/agent/agents"
	"deepaudit-go/internal/agent/core"
)

type BaseAgent = agentagents.BaseAgent
type OrchestratorAgent = agentagents.OrchestratorAgent
type ReconAgent = agentagents.ReconAgent
type AnalysisAgent = agentagents.AnalysisAgent
type VerificationAgent = agentagents.VerificationAgent

type AgentConfig = core.AgentConfig
type AgentResult = core.AgentResult
type AgentType = core.AgentType
type AgentStatus = core.AgentStatus
type Finding = core.Finding
type ProjectInfo = core.ProjectInfo
type TaskHandoff = core.TaskHandoff
type Severity = core.Severity
type VulnerabilityType = core.VulnerabilityType

const (
	AgentTypeOrchestrator = core.AgentTypeOrchestrator
	AgentTypeRecon        = core.AgentTypeRecon
	AgentTypeAnalysis     = core.AgentTypeAnalysis
	AgentTypeVerification = core.AgentTypeVerification
	StatusPending         = core.StatusPending
	StatusRunning         = core.StatusRunning
	StatusCompleted       = core.StatusCompleted
	StatusFailed          = core.StatusFailed
	StatusCancelled       = core.StatusCancelled
	SeverityCritical      = core.SeverityCritical
	SeverityHigh          = core.SeverityHigh
	SeverityMedium        = core.SeverityMedium
	SeverityLow           = core.SeverityLow
)
