package scanner

import (
	"deepaudit-go/internal/agent/core"
	"deepaudit-go/internal/service/rag"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type Rule struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Severity    core.Severity `json:"severity"`
	Pattern     string        `json:"pattern"`
	Description string        `json:"description"`
	Suggestion  string        `json:"suggestion"`
	Confidence  float64       `json:"confidence"`
}

type RuleEngine struct {
	rules      []Rule
	ragService *rag.RAGService
}

func NewRuleEngine() *RuleEngine {
	return &RuleEngine{
		rules:      initDefaultRules(),
		ragService: rag.NewRAGService(),
	}
}

func initDefaultRules() []Rule {
	return []Rule{
		{
			ID:          "sql-injection-001",
			Name:        "SQL Injection via String Concatenation",
			Type:        "sql_injection",
			Severity:    core.SeverityCritical,
			Pattern:     `(?i)(execute|query|raw)\s*\(\s*["'].*(?:SELECT|INSERT|UPDATE|DELETE).*\+`,
			Description: "Potential SQL injection via string concatenation",
			Suggestion:  "Use parameterized queries instead of string concatenation",
			Confidence:  0.9,
		},
		{
			ID:          "sql-injection-002",
			Name:        "SQL Injection via f-string",
			Type:        "sql_injection",
			Severity:    core.SeverityCritical,
			Pattern:     `(?i)f["'].*(?:SELECT|INSERT|UPDATE|DELETE).*{.*}`,
			Description: "Potential SQL injection via f-string formatting",
			Suggestion:  "Use parameterized queries instead of string formatting",
			Confidence:  0.85,
		},
		{
			ID:          "xss-innerHTML-001",
			Name:        "XSS via innerHTML",
			Type:        "xss",
			Severity:    core.SeverityHigh,
			Pattern:     `(?i)innerHTML\s*=`,
			Description: "Setting innerHTML can lead to XSS vulnerabilities",
			Suggestion:  "Use textContent or sanitize user input before setting innerHTML",
			Confidence:  0.8,
		},
		{
			ID:          "xss-dynamicip-001",
			Name:        "XSS via Dynamic HTML",
			Type:        "xss",
			Severity:    core.SeverityHigh,
			Pattern:     `(?i)(document\.write|write\(|\.html\s*\()`,
			Description: "Using document.write or equivalent can lead to XSS",
			Suggestion:  "Use safe DOM manipulation methods instead",
			Confidence:  0.85,
		},
		{
			ID:          "cmd-injection-001",
			Name:        "Command Injection via exec/system",
			Type:        "command_injection",
			Severity:    core.SeverityCritical,
			Pattern:     `(?i)(exec|system|shell_exec|spawn|execFile)\s*\(\s*(?:os\.system|subprocess|[^[])`,
			Description: "Dynamic command execution can lead to command injection",
			Suggestion:  "Avoid dynamic command execution; use allowlist validation",
			Confidence:  0.9,
		},
		{
			ID:          "cmd-injection-002",
			Name:        "Command Injection via shell=True",
			Type:        "command_injection",
			Severity:    core.SeverityCritical,
			Pattern:     `(?i)subprocess\.(run|call|Popen)\s*\([^)]*shell\s*=\s*True`,
			Description: "Using shell=True enables shell injection",
			Suggestion:  "Set shell=False and use list arguments",
			Confidence:  0.95,
		},
		{
			ID:          "path-traversal-001",
			Name:        "Path Traversal via Concatenation",
			Type:        "path_traversal",
			Severity:    core.SeverityHigh,
			Pattern:     `(?i)(open|readFile|read_file|sendFile)\s*\(\s*[^,]*\s*\+`,
			Description: "File path constructed via concatenation may allow path traversal",
			Suggestion:  "Use path.join() or realpath() to construct safe paths",
			Confidence:  0.8,
		},
		{
			ID:          "path-traversal-002",
			Name:        "Path Traversal with ../",
			Type:        "path_traversal",
			Severity:    core.SeverityHigh,
			Pattern:     `\.\.\/|\.\.\\`,
			Description: "Directory traversal pattern detected",
			Suggestion:  "Validate and sanitize user-provided paths",
			Confidence:  0.75,
		},
		{
			ID:          "ssrf-001",
			Name:        "SSRF via User Input in Request",
			Type:        "ssrf",
			Severity:    core.SeverityCritical,
			Pattern:     `(?i)(requests\.(get|post|put|delete)|fetch|urllib|curl)\s*\([^)]*(?:url|uri|endpoint)`,
			Description: "URL constructed from user input may enable SSRF",
			Suggestion:  "Validate and allowlist URL domains",
			Confidence:  0.8,
		},
		{
			ID:          "xxe-001",
			Name:        "XXE via XML Parsing",
			Type:        "xxe",
			Severity:    core.SeverityCritical,
			Pattern:     `(?i)(etree\.parse|ElementTree\.parse|XML\.parse|simplexml_load_string)\s*\(`,
			Description: "XML parsing without secure settings may enable XXE",
			Suggestion:  "Disable DTD processing and external entities",
			Confidence:  0.9,
		},
		{
			ID:          "deser-001",
			Name:        "Insecure Deserialization",
			Type:        "insecure_deserialization",
			Severity:    core.SeverityCritical,
			Pattern:     `(?i)(pickle\.loads|yaml\.load|unserialize|readObject)`,
			Description: "Deserializing untrusted data can lead to RCE",
			Suggestion:  "Use safe deserialization methods (yaml.safe_load, json.loads)",
			Confidence:  0.9,
		},
		{
			ID:          "secret-001",
			Name:        "Hardcoded Password",
			Type:        "hardcoded_secret",
			Severity:    core.SeverityHigh,
			Pattern:     `(?i)(password|passwd|pwd)\s*=\s*["'][^"']{6,}["']`,
			Description: "Hardcoded password detected",
			Suggestion:  "Use environment variables or secrets manager",
			Confidence:  0.85,
		},
		{
			ID:          "secret-002",
			Name:        "Hardcoded API Key",
			Type:        "hardcoded_secret",
			Severity:    core.SeverityHigh,
			Pattern:     `(?i)(api[_-]?key|secret[_-]?key|access[_-]?token)\s*=\s*["'][^"']{16,}["']`,
			Description: "Hardcoded API key detected",
			Suggestion:  "Use environment variables for secrets",
			Confidence:  0.9,
		},
		{
			ID:          "secret-003",
			Name:        "Private Key Exposure",
			Type:        "hardcoded_secret",
			Severity:    core.SeverityCritical,
			Pattern:     `-----BEGIN (?:RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`,
			Description: "Private key hardcoded in source",
			Suggestion:  "Use secure key management solution",
			Confidence:  0.95,
		},
		{
			ID:          "crypto-001",
			Name:        "Weak Cryptography - MD5/SHA1",
			Type:        "weak_crypto",
			Severity:    core.SeverityMedium,
			Pattern:     `(?i)(hashlib\.(md5|sha1)|CryptHash\.MD5|CryptHash\.SHA1)`,
			Description: "Weak hashing algorithm (MD5/SHA1) detected",
			Suggestion:  "Use SHA-256 or stronger hashing algorithms",
			Confidence:  0.9,
		},
		{
			ID:          "crypto-002",
			Name:        "Insecure Random",
			Type:        "weak_crypto",
			Severity:    core.SeverityMedium,
			Pattern:     `(?i)random\.(choice|sample|shuffle|randint)`,
			Description: "Using math.random for security-sensitive operations",
			Suggestion:  "Use crypto.getRandomValues() or secrets module",
			Confidence:  0.8,
		},
		{
			ID:          "auth-bypass-001",
			Name:        "Hardcoded Credentials Check",
			Type:        "authentication_bypass",
			Severity:    core.SeverityHigh,
			Pattern:     `(?i)(if|elif)\s*.*(?:password|passwd).*[==]=.*["']`,
			Description: "Direct comparison of hardcoded credentials",
			Suggestion:  "Use proper authentication mechanisms",
			Confidence:  0.85,
		},
	}
}

type ScanResult struct {
	FilePath   string          `json:"file_path"`
	Findings   []core.Finding  `json:"findings"`
	Statistics *ScanStatistics `json:"statistics"`
}

type ScanStatistics struct {
	TotalLines   int     `json:"total_lines"`
	ScannedLines int     `json:"scanned_lines"`
	IssuesFound  int     `json:"issues_found"`
	ScanTime     float64 `json:"scan_time_ms"`
}

func (e *RuleEngine) ScanFile(filePath, content string) *ScanResult {
	findings := make([]core.Finding, 0)
	totalLines := strings.Count(content, "\n") + 1

	for _, rule := range e.rules {
		re := regexp.MustCompile(rule.Pattern)
		matches := re.FindAllStringIndex(content, -1)

		for i, match := range matches {
			startLine := strings.Count(content[:match[0]], "\n") + 1
			endLine := strings.Count(content[:match[1]], "\n") + 1

			codeSnippet := e.extractCodeSnippet(content, match[0], match[1])

			finding := core.Finding{
				ID:                fmt.Sprintf("%s-%s-%d", filePath, rule.ID, i),
				Type:              core.VulnerabilityType(rule.Type),
				Severity:          rule.Severity,
				Title:             rule.Name,
				Description:       rule.Description,
				FilePath:          filePath,
				LineStart:         startLine,
				LineEnd:           endLine,
				CodeSnippet:       codeSnippet,
				Confidence:        rule.Confidence,
				NeedsVerification: rule.Severity == core.SeverityCritical || rule.Severity == core.SeverityHigh,
				Suggestion:        rule.Suggestion,
				CreatedAt:         TimeNow(),
			}
			findings = append(findings, finding)
		}
	}

	ragMatches := e.ragService.SearchVulnerabilities(content)
	for _, match := range ragMatches {
		finding := core.Finding{
			ID:                fmt.Sprintf("%s-rag-%s", filePath, match.Type),
			Type:              core.VulnerabilityType(match.Type),
			Severity:          core.Severity(match.Knowledge.Severity),
			Title:             match.Knowledge.Name,
			Description:       match.Knowledge.Description,
			FilePath:          filePath,
			LineStart:         1,
			Confidence:        match.Confidence,
			NeedsVerification: true,
			Suggestion:        "Refer to CWE-" + match.Knowledge.CWE,
			CreatedAt:         TimeNow(),
		}
		findings = append(findings, finding)
	}

	return &ScanResult{
		FilePath: filePath,
		Findings: findings,
		Statistics: &ScanStatistics{
			TotalLines:   totalLines,
			ScannedLines: totalLines,
			IssuesFound:  len(findings),
		},
	}
}

func (e *RuleEngine) extractCodeSnippet(content string, start, end int) string {
	lineStart := strings.LastIndex(content[:start], "\n") + 1
	lineEnd := start
	if end < len(content) {
		lineEnd = end
	}

	snippetStart := lineStart
	snippetEnd := lineEnd
	if snippetEnd-snippetStart > 200 {
		snippetEnd = snippetStart + 200
	}

	snippet := content[snippetStart:snippetEnd]
	snippet = strings.TrimSpace(snippet)

	if len(snippet) > 150 {
		snippet = snippet[:150] + "..."
	}

	return snippet
}

func (e *RuleEngine) GetRules() []Rule {
	return e.rules
}

func (e *RuleEngine) AddRule(rule Rule) {
	e.rules = append(e.rules, rule)
}

func TimeNow() time.Time {
	return time.Now()
}
