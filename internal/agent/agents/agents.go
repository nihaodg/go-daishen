package agent

import (
	"context"
	"deepaudit-go/internal/agent/core"
	"deepaudit-go/internal/service/llm"
	"fmt"
	"time"
)

type ReconAgent struct {
	*BaseAgent
}

func NewReconAgent(llmService *llm.LLMService) *ReconAgent {
	config := core.AgentConfig{
		Name:          "ReconAgent",
		AgentType:     core.AgentTypeRecon,
		MaxIterations: 10,
	}
	return &ReconAgent{
		BaseAgent: NewBaseAgent(config, llmService),
	}
}

func (r *ReconAgent) Run(ctx context.Context, input interface{}) (*core.AgentResult, error) {
	r.Stats.Iterations++
	r.emitEvent("thinking", "ReconAgent scanning project structure")

	systemPrompt := `You are the Recon Agent. Your job is to:
1. Analyze project structure and identify key files
2. Detect programming languages, frameworks, and dependencies
3. Identify entry points and high-risk areas
4. Find potentially vulnerable code patterns

Return your findings as JSON with this structure:
{
  "project_structure": {"summary": "...", "key_files": [...]},
  "tech_stack": {"languages": [...], "frameworks": [...], "databases": [...]},
  "recommended_tools": {"must_use": [...], "recommended": [...]},
  "entry_points": [{"type": "...", "file": "...", "line": 0, "function": "..."}],
  "high_risk_areas": [{"file": "...", "line": 0, "severity": "...", "reason": "..."}],
  "initial_findings": [{"title": "...", "file_path": "...", "line_start": 0, "severity": "..."}],
  "summary": "..."
}`

	codeContent := ""
	if data, ok := input.(map[string]interface{}); ok {
		if code, ok := data["code"].(string); ok {
			codeContent = code
		}
	}

	userPrompt := fmt.Sprintf("Analyze this project:\n%s", codeContent)

	response, err := r.callLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return &core.AgentResult{
			Success: false,
			Error:   err.Error(),
			Stats:   r.Stats,
		}, nil
	}

	projectInfo, err := r.parseProjectInfo(response)
	if err != nil {
		r.emitEvent("error", err.Error())
		return &core.AgentResult{
			Success: false,
			Error:   "Failed to parse project info: " + err.Error(),
			Stats:   r.Stats,
		}, nil
	}

	r.Stats.EndTime = new(time.Time)
	*r.Stats.EndTime = TimeNow()

	return &core.AgentResult{
		Success:     true,
		ProjectInfo: projectInfo,
		Stats:       r.Stats,
	}, nil
}

func (r *ReconAgent) parseProjectInfo(response string) (*core.ProjectInfo, error) {
	data, err := r.parseJSONResponse(response)
	if err != nil {
		return nil, err
	}

	info := &core.ProjectInfo{
		EntryPoints:   make([]core.EntryPoint, 0),
		HighRiskAreas: make([]core.RiskArea, 0),
	}

	if structure, ok := data["project_structure"].(map[string]interface{}); ok {
		info.Structure = structure
	}

	if techStack, ok := data["tech_stack"].(map[string]interface{}); ok {
		if langs, ok := techStack["languages"].([]interface{}); ok {
			for _, l := range langs {
				if s, ok := l.(string); ok {
					info.Languages = append(info.Languages, s)
				}
			}
		}
		if fwks, ok := techStack["frameworks"].([]interface{}); ok {
			for _, f := range fwks {
				if s, ok := f.(string); ok {
					info.Frameworks = append(info.Frameworks, s)
				}
			}
		}
	}

	if entryPoints, ok := data["entry_points"].([]interface{}); ok {
		for _, ep := range entryPoints {
			if epMap, ok := ep.(map[string]interface{}); ok {
				ep := core.EntryPoint{
					Type:     getString(epMap, "type"),
					File:     getString(epMap, "file"),
					Line:     getInt(epMap, "line"),
					Function: getString(epMap, "function"),
				}
				info.EntryPoints = append(info.EntryPoints, ep)
			}
		}
	}

	if riskAreas, ok := data["high_risk_areas"].([]interface{}); ok {
		for _, ra := range riskAreas {
			if raMap, ok := ra.(map[string]interface{}); ok {
				ra := core.RiskArea{
					File:     getString(raMap, "file"),
					Line:     getInt(raMap, "line"),
					Severity: getString(raMap, "severity"),
					Reason:   getString(raMap, "reason"),
				}
				info.HighRiskAreas = append(info.HighRiskAreas, ra)
			}
		}
	}

	return info, nil
}

type AnalysisAgent struct {
	*BaseAgent
}

func NewAnalysisAgent(llmService *llm.LLMService) *AnalysisAgent {
	config := core.AgentConfig{
		Name:          "AnalysisAgent",
		AgentType:     core.AgentTypeAnalysis,
		MaxIterations: 15,
	}
	return &AnalysisAgent{
		BaseAgent: NewBaseAgent(config, llmService),
	}
}

func (a *AnalysisAgent) Run(ctx context.Context, input interface{}) (*core.AgentResult, error) {
	a.Stats.Iterations++
	a.emitEvent("thinking", "AnalysisAgent searching for vulnerabilities")

	systemPrompt := `You are the Analysis Agent. Your job is to deeply analyze code for security vulnerabilities.

Analyze the provided code and identify:
1. SQL Injection vulnerabilities
2. Cross-Site Scripting (XSS)
3. Command Injection
4. Path Traversal
5. Server-Side Request Forgery (SSRF)
6. Insecure Deserialization
7. Hardcoded Secrets
8. Weak Cryptography
9. Authentication/Authorization issues
10. Business Logic flaws

Return findings as JSON:
{
  "findings": [{
    "vulnerability_type": "sql_injection|xss|command_injection|...",
    "severity": "critical|high|medium|low",
    "title": "Brief title",
    "file_path": "path/to/file",
    "line_start": 0,
    "line_end": 0,
    "code_snippet": "vulnerable code",
    "confidence": 0.9,
    "needs_verification": true,
    "description": "detailed description",
    "suggestion": "how to fix"
  }]
}`

	codeContent := ""
	var projectInfo *core.ProjectInfo

	if data, ok := input.(map[string]interface{}); ok {
		if code, ok := data["code"].(string); ok {
			codeContent = code
		}
		if pi, ok := data["project_info"].(*core.ProjectInfo); ok {
			projectInfo = pi
		}
	}

	userPrompt := fmt.Sprintf("Analyze this code:\n%s\n\nProject context: %v", codeContent, projectInfo)

	response, err := a.callLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return &core.AgentResult{
			Success: false,
			Error:   err.Error(),
			Stats:   a.Stats,
		}, nil
	}

	findings, err := a.parseFindings(response)
	if err != nil {
		a.emitEvent("error", err.Error())
	}

	a.Stats.EndTime = new(time.Time)
	*a.Stats.EndTime = TimeNow()

	return &core.AgentResult{
		Success:  true,
		Findings: findings,
		Stats:    a.Stats,
	}, nil
}

func (a *AnalysisAgent) parseFindings(response string) ([]core.Finding, error) {
	data, err := a.parseJSONResponse(response)
	if err != nil {
		return nil, err
	}

	findings := make([]core.Finding, 0)

	if findingsData, ok := data["findings"].([]interface{}); ok {
		for i, f := range findingsData {
			if fMap, ok := f.(map[string]interface{}); ok {
				finding := core.Finding{
					ID:                fmt.Sprintf("finding-%d", i),
					Type:              core.VulnerabilityType(getString(fMap, "vulnerability_type")),
					Severity:          core.Severity(getString(fMap, "severity")),
					Title:             getString(fMap, "title"),
					Description:       getString(fMap, "description"),
					FilePath:          getString(fMap, "file_path"),
					LineStart:         getInt(fMap, "line_start"),
					LineEnd:           getInt(fMap, "line_end"),
					CodeSnippet:       getString(fMap, "code_snippet"),
					Confidence:        getFloat(fMap, "confidence"),
					NeedsVerification: getBool(fMap, "needs_verification"),
					Suggestion:        getString(fMap, "suggestion"),
					CreatedAt:         TimeNow(),
				}
				findings = append(findings, finding)
			}
		}
	}

	return findings, nil
}

type VerificationAgent struct {
	*BaseAgent
}

func NewVerificationAgent(llmService *llm.LLMService) *VerificationAgent {
	config := core.AgentConfig{
		Name:          "VerificationAgent",
		AgentType:     core.AgentTypeVerification,
		MaxIterations: 10,
	}
	return &VerificationAgent{
		BaseAgent: NewBaseAgent(config, llmService),
	}
}

func (v *VerificationAgent) Run(ctx context.Context, input interface{}) (*core.AgentResult, error) {
	v.Stats.Iterations++
	v.emitEvent("thinking", "VerificationAgent verifying vulnerabilities")

	systemPrompt := `You are the Verification Agent. Your job is to verify if reported vulnerabilities are real or false positives.

For each finding:
1. Analyze the code context
2. Create a test case to verify
3. Determine if it's confirmed, likely, uncertain, or false_positive
4. If confirmed, provide a proof of concept

Return verification results as JSON:
{
  "verifications": [{
    "finding_id": "finding-0",
    "status": "confirmed|likely|uncertain|false_positive",
    "message": "explanation",
    "poc": "proof of concept code if confirmed",
    "fixed": false
  }]
}`

	var findings []core.Finding
	var codeContent string

	if data, ok := input.(map[string]interface{}); ok {
		if f, ok := data["findings"].([]core.Finding); ok {
			findings = f
		}
		if code, ok := data["code"].(string); ok {
			codeContent = code
		}
	}

	userPrompt := fmt.Sprintf("Verify these findings:\n%v\n\nCode context:\n%s", findings, codeContent)

	response, err := v.callLLM(ctx, systemPrompt, userPrompt)
	if err != nil {
		return &core.AgentResult{
			Success: false,
			Error:   err.Error(),
			Stats:   v.Stats,
		}, nil
	}

	verifiedFindings, err := v.parseVerifications(response, findings)
	if err != nil {
		v.emitEvent("error", err.Error())
	}

	v.Stats.EndTime = new(time.Time)
	*v.Stats.EndTime = TimeNow()

	return &core.AgentResult{
		Success:  true,
		Findings: verifiedFindings,
		Stats:    v.Stats,
	}, nil
}

func (v *VerificationAgent) parseVerifications(response string, originalFindings []core.Finding) ([]core.Finding, error) {
	data, err := v.parseJSONResponse(response)
	if err != nil {
		return originalFindings, err
	}

	if verifications, ok := data["verifications"].([]interface{}); ok {
		for _, v := range verifications {
			if vMap, ok := v.(map[string]interface{}); ok {
				findingID := getString(vMap, "finding_id")
				status := getString(vMap, "status")

				for i := range originalFindings {
					if originalFindings[i].ID == findingID {
						originalFindings[i].Verified = status == "confirmed" || status == "likely"
						if poc := getString(vMap, "poc"); poc != "" {
							originalFindings[i].ProofOfConcept = poc
						}
						break
					}
				}
			}
		}
	}

	return originalFindings, nil
}

func TimeNow() time.Time {
	return time.Now()
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getInt(m map[string]interface{}, key string) int {
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return 0
}

func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0.0
}

func getBool(m map[string]interface{}, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

func parseStringList(data interface{}) []string {
	if list, ok := data.([]interface{}); ok {
		result := make([]string, 0, len(list))
		for _, item := range list {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}
