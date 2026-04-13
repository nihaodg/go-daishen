package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type InstantAnalysis struct {
	ID             string    `gorm:"type:uuid;primary_key" json:"id"`
	UserID         string    `gorm:"type:uuid;index;not null" json:"user_id"`
	Language       string    `gorm:"not null" json:"language"`
	CodeContent    string    `gorm:"type:text" json:"code_content,omitempty"`
	AnalysisResult string    `gorm:"type:text" json:"analysis_result"`
	IssuesCount    int       `json:"issues_count"`
	QualityScore   float64   `json:"quality_score"`
	AnalysisTime   float64   `json:"analysis_time"`
	CreatedAt      time.Time `json:"created_at"`
}

func (ia *InstantAnalysis) BeforeCreate(tx *gorm.DB) error {
	if ia.ID == "" {
		ia.ID = uuid.New().String()
	}
	return nil
}

type AuditTask struct {
	ID              string     `gorm:"type:uuid;primary_key" json:"id"`
	ProjectID       string     `gorm:"type:uuid;index;not null" json:"project_id"`
	TaskType        string     `gorm:"not null" json:"task_type"`
	Status          string     `gorm:"default:pending" json:"status"`
	BranchName      string     `json:"branch_name,omitempty"`
	ExcludePatterns string     `gorm:"type:text" json:"exclude_patterns,omitempty"`
	ScanConfig      string     `gorm:"type:text" json:"scan_config,omitempty"`
	TotalFiles      int        `gorm:"default:0" json:"total_files"`
	ScannedFiles    int        `gorm:"default:0" json:"scanned_files"`
	TotalLines      int        `gorm:"default:0" json:"total_lines"`
	IssuesCount     int        `gorm:"default:0" json:"issues_count"`
	QualityScore    float64    `gorm:"default:0" json:"quality_score"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	CreatedBy       string     `gorm:"type:uuid;index;not null" json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	Project         *Project   `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	Creator         *User      `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

func (at *AuditTask) BeforeCreate(tx *gorm.DB) error {
	if at.ID == "" {
		at.ID = uuid.New().String()
	}
	return nil
}

type AuditIssue struct {
	ID            string     `gorm:"type:uuid;primary_key" json:"id"`
	TaskID        string     `gorm:"type:uuid;index;not null" json:"task_id"`
	FilePath      string     `json:"file_path"`
	LineNumber    int        `json:"line_number,omitempty"`
	ColumnNumber  int        `json:"column_number,omitempty"`
	IssueType     string     `gorm:"not null" json:"issue_type"`
	Severity      string     `gorm:"not null" json:"severity"`
	Title         string     `gorm:"not null" json:"title"`
	Message       string     `json:"message,omitempty"`
	Description   string     `json:"description,omitempty"`
	Suggestion    string     `json:"suggestion,omitempty"`
	CodeSnippet   string     `json:"code_snippet,omitempty"`
	AIExplanation string     `gorm:"type:text" json:"ai_explanation,omitempty"`
	Status        string     `gorm:"default:open" json:"status"`
	ResolvedBy    string     `json:"resolved_by,omitempty"`
	ResolvedAt    *time.Time `json:"resolved_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	Task          *AuditTask `gorm:"foreignKey:TaskID" json:"task,omitempty"`
}

func (ai *AuditIssue) BeforeCreate(tx *gorm.DB) error {
	if ai.ID == "" {
		ai.ID = uuid.New().String()
	}
	return nil
}
