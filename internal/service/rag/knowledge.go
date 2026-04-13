package rag

import (
	"math"
	"regexp"
	"strings"
)

type VulnerabilityKnowledge struct {
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	CWE         string   `json:"cwe"`
	CVE         string   `json:"cwe"`
	Severity    string   `json:"severity"`
	Patterns    []string `json:"patterns"`
	FixPatterns []string `json:"fix_patterns"`
}

type FrameworkKnowledge struct {
	Name          string   `json:"name"`
	Version       string   `json:"version"`
	SecurityNotes []string `json:"security_notes"`
	CommonVulns   []string `json:"common_vulnerabilities"`
}

type RAGService struct {
	vulnerabilities map[string][]VulnerabilityKnowledge
	frameworks      map[string][]FrameworkKnowledge
}

func NewRAGService() *RAGService {
	return &RAGService{
		vulnerabilities: initVulnerabilityKnowledge(),
		frameworks:      initFrameworkKnowledge(),
	}
}

func initVulnerabilityKnowledge() map[string][]VulnerabilityKnowledge {
	vulns := make(map[string][]VulnerabilityKnowledge)

	vulns["sql_injection"] = []VulnerabilityKnowledge{
		{
			Type:        "sql_injection",
			Name:        "SQL Injection",
			Description: "SQL injection vulnerabilities occur when user input is incorrectly filtered or not strongly typed.",
			CWE:         "CWE-89",
			Severity:    "critical",
			Patterns: []string{
				`(?i)execute\s*\(\s*["'].*SELECT.*["']`,
				`(?i)query\s*\(\s*["'].*SELECT.*["']`,
				`(?i)raw\s*\(\s*["'].*SELECT.*["']`,
				`(?i)\+.*["'].*SELECT.*["']`,
				`(?i)format.*%s.*SELECT`,
			},
			FixPatterns: []string{
				`(?i)execute\s*\(\s*.*,.*\[.*\]`,
				`(?i)query\s*\(\s*.*,.*\[.*\]`,
				`(?i)prepared.*statement`,
			},
		},
	}

	vulns["xss"] = []VulnerabilityKnowledge{
		{
			Type:        "xss",
			Name:        "Cross-Site Scripting",
			Description: "XSS vulnerabilities allow attackers to inject malicious scripts into web pages viewed by other users.",
			CWE:         "CWE-79",
			Severity:    "high",
			Patterns: []string{
				`(?i)innerHTML\s*=`,
				`(?i)outerHTML\s*=`,
				`(?i)document\.write`,
				`(?i)\.html\s*\(`,
				`(?i)v-html\s*=`,
				`(?i)dangerouslySetInnerHTML`,
			},
			FixPatterns: []string{
				`(?i)textContent\s*=`,
				`(?i)innerText\s*=`,
				`(?i)encode.*html`,
				`(?i)sanitize`,
			},
		},
	}

	vulns["command_injection"] = []VulnerabilityKnowledge{
		{
			Type:        "command_injection",
			Name:        "Command Injection",
			Description: "Command injection vulnerabilities allow attackers to execute arbitrary commands on the host system.",
			CWE:         "CWE-78",
			Severity:    "critical",
			Patterns: []string{
				`(?i)exec\s*\(`,
				`(?i)system\s*\(`,
				`(?i)shell_exec\s*\(`,
				`(?i)spawn\s*\(`,
				`(?i)execFile\s*\(`,
				`(?i)os\.system\s*\(`,
				`(?i)subprocess\.`,
				`(?i)ProcessBuilder`,
			},
			FixPatterns: []string{
				`(?i)exec\s*\(\s*\[.*\]`,
				`(?i)shlex\.quote`,
				`(?i)argparse`,
			},
		},
	}

	vulns["path_traversal"] = []VulnerabilityKnowledge{
		{
			Type:        "path_traversal",
			Name:        "Path Traversal",
			Description: "Path traversal vulnerabilities allow attackers to access files outside the intended directory.",
			CWE:         "CWE-22",
			Severity:    "high",
			Patterns: []string{
				`(?i)open\s*\(\s*.*\+`,
				`(?i)readFile\s*\(\s*.*\+`,
				`(?i)read_file\s*\(\s*.*\+`,
				`(?i)sendFile\s*\(\s*.*\+`,
				`\.\.\/`,
				`\.\.\\`,
			},
			FixPatterns: []string{
				`(?i)realpath\s*\(`,
				`(?i)path\.resolve\s*\(`,
				`(?i)os\.path\.abspath`,
			},
		},
	}

	vulns["ssrf"] = []VulnerabilityKnowledge{
		{
			Type:        "ssrf",
			Name:        "Server-Side Request Forgery",
			Description: "SSRF vulnerabilities allow attackers to induce server-side requests to arbitrary domains.",
			CWE:         "CWE-918",
			Severity:    "critical",
			Patterns: []string{
				`(?i)requests\.get\s*\(\s*.*input`,
				`(?i)requests\.post\s*\(\s*.*input`,
				`(?i)fetch\s*\(\s*.*input`,
				`(?i)urllib`,
				`(?i)curl_setopt\s*\(\s*CURLOPT_URL`,
			},
			FixPatterns: []string{
				`(?i)allowlist`,
				`(?i)validate.*url`,
				`(?i)blocklist`,
			},
		},
	}

	vulns["xxe"] = []VulnerabilityKnowledge{
		{
			Type:        "xxe",
			Name:        "XML External Entity",
			Description: "XXE vulnerabilities allow attackers to read internal files via XML parsing.",
			CWE:         "CWE-611",
			Severity:    "critical",
			Patterns: []string{
				`(?i)etree\.parse`,
				`(?i)ElementTree\.parse`,
				`(?i)XML\.parse`,
				`(?i)simplexml_load_string`,
				`(?i)loadXML`,
			},
			FixPatterns: []string{
				`(?i)DTDLoading`,
				`(?i)XMLConstants\.FEATURE_SECURE_PROCESSING`,
				`(?i)setFeature.*XMLConstants`,
			},
		},
	}

	vulns["insecure_deserialization"] = []VulnerabilityKnowledge{
		{
			Type:        "insecure_deserialization",
			Name:        "Insecure Deserialization",
			Description: "Insecure deserialization can lead to remote code execution.",
			CWE:         "CWE-502",
			Severity:    "critical",
			Patterns: []string{
				`(?i)pickle\.loads`,
				`(?i)yaml\.load\s*\(`,
				`(?i)json\.loads.*input`,
				`(?i)unserialize\s*\(`,
				`(?i)ObjectInputStream`,
			},
			FixPatterns: []string{
				`(?i)pickle\.SafeUnpickler`,
				`(?i)yaml\.safe_load`,
				`(?i)json\.loads`,
			},
		},
	}

	vulns["hardcoded_secret"] = []VulnerabilityKnowledge{
		{
			Type:        "hardcoded_secret",
			Name:        "Hardcoded Secret",
			Description: "Hardcoded secrets such as passwords or API keys pose serious security risks.",
			CWE:         "CWE-798",
			Severity:    "high",
			Patterns: []string{
				`(?i)password\s*=\s*["'][^"']{8,}["']`,
				`(?i)api[_-]?key\s*=\s*["'][^"']{16,}["']`,
				`(?i)secret\s*=\s*["'][^"']{16,}["']`,
				`(?i)token\s*=\s*["'][^"']{16,}["']`,
				`(?i)private[_-]?key\s*=\s*["']`,
				`(?i)AWS_ACCESS_KEY`,
				`(?i)github.*token`,
			},
			FixPatterns: []string{
				`(?i)os\.getenv\s*\(`,
				`(?i)process\.env`,
				`(?i)os\.environ`,
				`(?i)secrets\.manager`,
			},
		},
	}

	return vulns
}

func initFrameworkKnowledge() map[string][]FrameworkKnowledge {
	frameworks := make(map[string][]FrameworkKnowledge)

	frameworks["react"] = []FrameworkKnowledge{
		{
			Name:    "React",
			Version: "16+",
			SecurityNotes: []string{
				"Use dangerouslySetInnerHTML sparingly and always sanitize",
				"Validate and sanitize all user inputs",
				"Avoid inline styles from user input",
			},
			CommonVulns: []string{"xss", "csrf"},
		},
	}

	frameworks["express"] = []FrameworkKnowledge{
		{
			Name:    "Express.js",
			Version: "4.x",
			SecurityNotes: []string{
				"Use helmet middleware for security headers",
				"Enable CORS with proper configuration",
				"Validate request bodies with express-validator",
			},
			CommonVulns: []string{"xss", "sql_injection", "ssrf"},
		},
	}

	frameworks["django"] = []FrameworkKnowledge{
		{
			Name:    "Django",
			Version: "3.x+",
			SecurityNotes: []string{
				"Use Django ORM for database queries",
				"Enable CSRF protection",
				"Use @login_required for authenticated views",
			},
			CommonVulns: []string{"sql_injection", "xss", "csrf"},
		},
	}

	frameworks["flask"] = []FrameworkKnowledge{
		{
			Name:    "Flask",
			Version: "2.x",
			SecurityNotes: []string{
				"Use Flask-WTF for form validation",
				"Set SESSION_COOKIE_SECURE=True in production",
				"Avoid eval() or exec() in Flask routes",
			},
			CommonVulns: []string{"xss", "command_injection", "ssrf"},
		},
	}

	frameworks["fastapi"] = []FrameworkKnowledge{
		{
			Name:    "FastAPI",
			Version: "0.70+",
			SecurityNotes: []string{
				"Use Pydantic for request validation",
				"Implement OAuth2 with JWT for authentication",
				"Use SQLAlchemy ORM for database operations",
			},
			CommonVulns: []string{"sql_injection", "ssrf"},
		},
	}

	return frameworks
}

func (r *RAGService) SearchVulnerabilities(code string) []VulnerabilityMatch {
	matches := make([]VulnerabilityMatch, 0)

	for vulnType, knowledges := range r.vulnerabilities {
		for _, knowledge := range knowledges {
			for _, pattern := range knowledge.Patterns {
				re := regexp.MustCompile(pattern)
				if re.MatchString(code) {
					matches = append(matches, VulnerabilityMatch{
						Type:       vulnType,
						Knowledge:  knowledge,
						MatchIndex: re.FindStringIndex(code),
						Confidence: r.calculateConfidence(pattern, code),
					})
				}
			}
		}
	}

	return matches
}

type VulnerabilityMatch struct {
	Type       string
	Knowledge  VulnerabilityKnowledge
	MatchIndex []int
	Confidence float64
}

func (r *RAGService) calculateConfidence(pattern, code string) float64 {
	matched := regexp.MustCompile(pattern).FindAllString(code, -1)
	count := len(matched)
	if count == 0 {
		return 0.0
	}
	return math.Min(1.0, float64(count)*0.2+0.5)
}

func (r *RAGService) GetFrameworkKnowledge(framework string) []FrameworkKnowledge {
	framework = strings.ToLower(framework)
	if knowledges, ok := r.frameworks[framework]; ok {
		return knowledges
	}
	return nil
}

func (r *RAGService) GetVulnerabilityTypes() []string {
	types := make([]string, 0, len(r.vulnerabilities))
	for t := range r.vulnerabilities {
		types = append(types, t)
	}
	return types
}

func (r *RAGService) GetKnowledgeByType(vulnType string) []VulnerabilityKnowledge {
	if knowledges, ok := r.vulnerabilities[vulnType]; ok {
		return knowledges
	}
	return nil
}
