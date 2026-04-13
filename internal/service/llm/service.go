package llm

import (
	"deepaudit-go/internal/config"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
)

type LLMService struct {
	client *openai.Client
	model  string
}

type AnalysisResult struct {
	Issues       []Issue `json:"issues"`
	QualityScore float64 `json:"quality_score"`
	Summary      Summary `json:"summary"`
	Metrics      Metrics `json:"metrics"`
}

type Issue struct {
	Type          string `json:"type"`
	Severity      string `json:"severity"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Suggestion    string `json:"suggestion"`
	Line          int    `json:"line"`
	Column        int    `json:"column,omitempty"`
	CodeSnippet   string `json:"code_snippet"`
	AIExplanation string `json:"ai_explanation,omitempty"`
}

type Summary struct {
	TotalIssues    int `json:"total_issues"`
	CriticalIssues int `json:"critical_issues"`
	HighIssues     int `json:"high_issues"`
	MediumIssues   int `json:"medium_issues"`
	LowIssues      int `json:"low_issues"`
}

type Metrics struct {
	Complexity      float64 `json:"complexity"`
	Maintainability float64 `json:"maintainability"`
	Security        float64 `json:"security"`
	Performance     float64 `json:"performance"`
}

func NewLLMService(cfg *config.LLMConfig) *LLMService {
	config := openai.DefaultConfig(cfg.APIKey)
	if cfg.BaseURL != "" {
		config.BaseURL = cfg.BaseURL
	}

	client := openai.NewClientWithConfig(config)
	return &LLMService{
		client: client,
		model:  cfg.Model,
	}
}

func (s *LLMService) AnalyzeCode(code, language string) (*AnalysisResult, error) {
	prompt := buildAnalysisPrompt(code, language)

	resp, err := s.client.CreateChatCompletion(
		nil,
		openai.ChatCompletionRequest{
			Model: s.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: "You are a professional code security audit expert. Analyze the provided code and return results in JSON format.",
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			Temperature: 0.3,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("LLM request failed: %w", err)
	}

	content := resp.Choices[0].Message.Content
	content = cleanJSONResponse(content)

	var result AnalysisResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return s.fallbackAnalysis(code, language)
	}

	return &result, nil
}

func (s *LLMService) AnalyzeCodeWithRules(code, language, ruleSetID, promptTemplateID string) (*AnalysisResult, error) {
	return s.AnalyzeCode(code, language)
}

func (s *LLMService) fallbackAnalysis(code, language string) (*AnalysisResult, error) {
	result := &AnalysisResult{
		Issues:       []Issue{},
		QualityScore: 85.0,
		Summary: Summary{
			TotalIssues:    0,
			CriticalIssues: 0,
			HighIssues:     0,
			MediumIssues:   0,
			LowIssues:      0,
		},
		Metrics: Metrics{
			Complexity:      5.0,
			Maintainability: 80.0,
			Security:        75.0,
			Performance:     85.0,
		},
	}

	lines := strings.Split(code, "\n")
	for i, line := range lines {
		lineNum := i + 1
		if strings.Contains(line, "eval(") {
			result.Issues = append(result.Issues, Issue{
				Type:        "security",
				Severity:    "high",
				Title:       "Use of eval() detected",
				Description: "The use of eval() is a security risk as it can execute arbitrary code.",
				Suggestion:  "Avoid using eval(). Use safer alternatives like JSON.parse() for data or Function constructor with caution.",
				Line:        lineNum,
				CodeSnippet: strings.TrimSpace(line),
			})
		}
		if strings.Contains(line, "password") && strings.Contains(line, "=") && !strings.Contains(line, "//") {
			if !strings.Contains(line, "passwordHash") && !strings.Contains(line, "hashed") {
				result.Issues = append(result.Issues, Issue{
					Type:        "security",
					Severity:    "high",
					Title:       "Potential hardcoded password",
					Description: "Found what appears to be a hardcoded password in the code.",
					Suggestion:  "Use environment variables or a secure secrets manager instead of hardcoding passwords.",
					Line:        lineNum,
					CodeSnippet: strings.TrimSpace(line),
				})
			}
		}
		if strings.Contains(line, "SELECT") && strings.Contains(line, "'") && strings.Contains(line, "+") {
			result.Issues = append(result.Issues, Issue{
				Type:        "sql_injection",
				Severity:    "critical",
				Title:       "Potential SQL injection vulnerability",
				Description: "String concatenation detected in SQL query which could lead to SQL injection.",
				Suggestion:  "Use parameterized queries or prepared statements instead of string concatenation.",
				Line:        lineNum,
				CodeSnippet: strings.TrimSpace(line),
			})
		}
		if strings.Contains(line, "innerHTML") {
			result.Issues = append(result.Issues, Issue{
				Type:        "xss",
				Severity:    "high",
				Title:       "Potential XSS vulnerability",
				Description: "Use of innerHTML can lead to cross-site scripting (XSS) vulnerabilities.",
				Suggestion:  "Use textContent or sanitize user input before setting innerHTML.",
				Line:        lineNum,
				CodeSnippet: strings.TrimSpace(line),
			})
		}
		if strings.Contains(line, "exec(") || strings.Contains(line, "spawn(") {
			result.Issues = append(result.Issues, Issue{
				Type:        "command_injection",
				Severity:    "critical",
				Title:       "Potential command injection",
				Description: "Dynamic command execution detected which could allow arbitrary command injection.",
				Suggestion:  "Avoid dynamic command execution. If necessary, validate and sanitize all inputs thoroughly.",
				Line:        lineNum,
				CodeSnippet: strings.TrimSpace(line),
			})
		}
	}

	result.Summary.TotalIssues = len(result.Issues)
	for _, issue := range result.Issues {
		switch issue.Severity {
		case "critical":
			result.Summary.CriticalIssues++
		case "high":
			result.Summary.HighIssues++
		case "medium":
			result.Summary.MediumIssues++
		case "low":
			result.Summary.LowIssues++
		}
	}

	if result.Summary.TotalIssues > 0 {
		result.QualityScore = 100.0 - float64(result.Summary.CriticalIssues*20) - float64(result.Summary.HighIssues*10) - float64(result.Summary.MediumIssues*5)
		if result.QualityScore < 0 {
			result.QualityScore = 0
		}
	}

	return result, nil
}

func buildAnalysisPrompt(code, language string) string {
	return "Please analyze the following " + language + " code for security vulnerabilities, bugs, and code quality issues.\n\n" +
		"Code:\n```" + language + "\n" + code + "\n```\n\n" +
		"Return your analysis in the following JSON format:\n" +
		`{
  "issues": [
    {
      "type": "security|bug|style|performance",
      "severity": "critical|high|medium|low",
      "title": "Issue title",
      "description": "Detailed description of the issue",
      "suggestion": "How to fix this issue",
      "line": line_number,
      "code_snippet": "The problematic code"
    }
  ],
  "quality_score": 0-100,
  "summary": {
    "total_issues": number,
    "critical_issues": number,
    "high_issues": number,
    "medium_issues": number,
    "low_issues": number
  },
  "metrics": {
    "complexity": 0-10,
    "maintainability": 0-100,
    "security": 0-100,
    "performance": 0-100
  }
}
`
}

func cleanJSONResponse(content string) string {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content)
}

type RateLimiter struct {
	requests map[string][]time.Time
	limit    int
	window   time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	now := time.Now()
	windowStart := now.Add(-rl.window)

	if _, ok := rl.requests[key]; !ok {
		rl.requests[key] = []time.Time{now}
		return true
	}

	var validRequests []time.Time
	for _, t := range rl.requests[key] {
		if t.After(windowStart) {
			validRequests = append(validRequests, t)
		}
	}

	if len(validRequests) >= rl.limit {
		rl.requests[key] = validRequests
		return false
	}

	rl.requests[key] = append(validRequests, now)
	return true
}

func (s *LLMService) Chat(systemPrompt, userPrompt string) (string, error) {
	resp, err := s.client.CreateChatCompletion(
		nil,
		openai.ChatCompletionRequest{
			Model: s.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: userPrompt,
				},
			},
			Temperature: 0.3,
		},
	)
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	return resp.Choices[0].Message.Content, nil
}

func (s *LLMService) ChatWithMessages(messages []openai.ChatCompletionMessage) (string, error) {
	resp, err := s.client.CreateChatCompletion(
		nil,
		openai.ChatCompletionRequest{
			Model:       s.model,
			Messages:    messages,
			Temperature: 0.3,
		},
	)
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	return resp.Choices[0].Message.Content, nil
}
