package agent

import (
	"context"
	"deepaudit-go/internal/agent/core"
	"deepaudit-go/internal/service/llm"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

type BaseAgent struct {
	Config     core.AgentConfig
	LLMService *llm.LLMService
	Stats      *core.AgentStats
	events     []AgentEvent
	mu         sync.RWMutex
}

type AgentEvent struct {
	Type      string         `json:"type"`
	Agent     core.AgentType `json:"agent"`
	Data      interface{}    `json:"data"`
	Timestamp time.Time      `json:"timestamp"`
}

func NewBaseAgent(config core.AgentConfig, llmService *llm.LLMService) *BaseAgent {
	return &BaseAgent{
		Config:     config,
		LLMService: llmService,
		Stats:      core.NewAgentStats(),
		events:     make([]AgentEvent, 0),
	}
}

func (a *BaseAgent) GetConfig() core.AgentConfig {
	return a.Config
}

func (a *BaseAgent) GetStats() *core.AgentStats {
	return a.Stats
}

func (a *BaseAgent) emitEvent(eventType string, data interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, AgentEvent{
		Type:      eventType,
		Agent:     a.Config.AgentType,
		Data:      data,
		Timestamp: time.Now(),
	})
}

func (a *BaseAgent) GetEvents() []AgentEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()
	events := make([]AgentEvent, len(a.events))
	copy(events, a.events)
	return events
}

func (a *BaseAgent) Run(ctx context.Context, input interface{}) (*core.AgentResult, error) {
	a.Stats.Iterations++
	return &core.AgentResult{
		Success: true,
		Stats:   a.Stats,
	}, nil
}

func (a *BaseAgent) callLLM(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	a.Stats.LLMCalls++

	if a.LLMService == nil {
		return "", fmt.Errorf("LLM service not configured")
	}

	resp, err := a.LLMService.Chat(systemPrompt, userPrompt)
	if err != nil {
		a.Stats.Errors++
		return "", err
	}

	return resp, nil
}

func (a *BaseAgent) parseActionResponse(response string) (action, actionInput string, err error) {
	lines := strings.Split(response, "\n")
	var actionLine, inputLines []string
	inInput := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Action:") {
			actionLine = append(actionLine, strings.TrimPrefix(line, "Action:"))
		} else if strings.HasPrefix(line, "Action Input:") {
			inInput = true
			inputLines = append(inputLines, strings.TrimPrefix(line, "Action Input:"))
		} else if inInput && line != "" && !strings.HasPrefix(line, "Observation:") {
			inputLines = append(inputLines, line)
		} else if strings.HasPrefix(line, "Observation:") {
			break
		}
	}

	action = strings.TrimSpace(strings.Join(actionLine, " "))
	actionInput = strings.TrimSpace(strings.Join(inputLines, "\n"))
	return
}

func (a *BaseAgent) parseJSONResponse(response string) (map[string]interface{}, error) {
	cleaned := strings.TrimSpace(response)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (a *BaseAgent) createHandoff(toAgent core.AgentType, summary string, findings []core.Finding, actions []string) *core.TaskHandoff {
	return &core.TaskHandoff{
		FromAgent:          a.Config.AgentType,
		ToAgent:            toAgent,
		Summary:            summary,
		KeyFindings:        findings,
		RecommendedActions: actions,
		Context:            make(map[string]interface{}),
		CreatedAt:          time.Now(),
	}
}

type OrchestratorAgent struct {
	*BaseAgent
	subAgents map[core.AgentType]*BaseAgent
}

func NewOrchestratorAgent(llmService *llm.LLMService) *OrchestratorAgent {
	config := core.AgentConfig{
		Name:          "Orchestrator",
		AgentType:     core.AgentTypeOrchestrator,
		MaxIterations: 20,
		Timeout:       30 * time.Minute,
	}
	agent := &OrchestratorAgent{
		BaseAgent: NewBaseAgent(config, llmService),
		subAgents: make(map[core.AgentType]*BaseAgent),
	}
	return agent
}

func (o *OrchestratorAgent) RegisterSubAgent(agent *BaseAgent) {
	o.subAgents[agent.Config.AgentType] = agent
}

func (o *OrchestratorAgent) Run(ctx context.Context, input interface{}) (*core.AgentResult, error) {
	var projectInfo *core.ProjectInfo
	var allFindings []core.Finding

	if data, ok := input.(map[string]interface{}); ok {
		if pi, ok := data["project_info"].(*core.ProjectInfo); ok {
			projectInfo = pi
		}
	}

	_ = projectInfo
	_ = allFindings

	o.Stats.Iterations++
	o.emitEvent("thinking", "Orchestrator analyzing project")

	systemPrompt := `You are the Orchestrator of a security audit team. Your job is to coordinate Recon, Analysis, and Verification agents to find vulnerabilities in code.

You have access to the following actions:
- dispatch_agent: Send work to a sub-agent (recon, analysis, verification)
- summarize: Aggregate findings from all agents
- finish: Complete the audit and generate final report

Always respond in the following format:
Thought: <your thinking>
Action: <action_name>
Action Input: <json input for the action>

Start by dispatching the Recon agent to gather project information.`

	userPrompt := fmt.Sprintf("Please begin the security audit. Project info: %v", input)

	response, err := o.callLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return &core.AgentResult{
			Success: false,
			Error:   err.Error(),
			Stats:   o.Stats,
		}, nil
	}

	action, actionInput, _ := o.parseActionResponse(response)

	for action != "finish" && o.Stats.Iterations < o.Config.MaxIterations {
		o.Stats.Iterations++

		switch action {
		case "dispatch_agent":
			var dispatch struct {
				AgentType string      `json:"agent_type"`
				Input     interface{} `json:"input"`
			}
			if err := json.Unmarshal([]byte(actionInput), &dispatch); err == nil {
				o.emitEvent("dispatch", dispatch)
			}

		case "summarize":
			o.emitEvent("summarize", "Aggregating findings")
		}

		response, err = o.callLLM(ctx, systemPrompt, fmt.Sprintf("Current findings: %v", allFindings))
		if err != nil {
			break
		}
		action, actionInput, _ = o.parseActionResponse(response)
	}

	o.Stats.EndTime = new(time.Time)
	*o.Stats.EndTime = time.Now()

	return &core.AgentResult{
		Success:     true,
		Data:        map[string]interface{}{"status": "completed"},
		Findings:    allFindings,
		ProjectInfo: projectInfo,
		Stats:       o.Stats,
	}, nil
}
