package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditRule struct {
	ID          string    `gorm:"type:uuid;primary_key" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description,omitempty"`
	RuleType    string    `gorm:"not null" json:"rule_type"`
	Language    string    `json:"language,omitempty"`
	Pattern     string    `gorm:"type:text" json:"pattern,omitempty"`
	Severity    string    `json:"severity,omitempty"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedBy   string    `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (ar *AuditRule) BeforeCreate(tx *gorm.DB) error {
	if ar.ID == "" {
		ar.ID = uuid.New().String()
	}
	return nil
}

type PromptTemplate struct {
	ID           string    `gorm:"type:uuid;primary_key" json:"id"`
	Name         string    `gorm:"not null" json:"name"`
	Description  string    `json:"description,omitempty"`
	TemplateType string    `json:"template_type,omitempty"`
	ContentZH    string    `gorm:"type:text" json:"content_zh,omitempty"`
	ContentEN    string    `gorm:"type:text" json:"content_en,omitempty"`
	Variables    string    `gorm:"type:text" json:"variables,omitempty"`
	IsDefault    bool      `gorm:"default:false" json:"is_default"`
	IsSystem     bool      `gorm:"default:false" json:"is_system"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	SortOrder    int       `gorm:"default:0" json:"sort_order"`
	CreatedBy    string    `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (pt *PromptTemplate) BeforeCreate(tx *gorm.DB) error {
	if pt.ID == "" {
		pt.ID = uuid.New().String()
	}
	return nil
}

type AgentTask struct {
	ID            string     `gorm:"type:uuid;primary_key" json:"id"`
	ProjectID     string     `gorm:"type:uuid;index;not null" json:"project_id"`
	Status        string     `gorm:"default:pending" json:"status"`
	TaskConfig    string     `gorm:"type:text" json:"task_config,omitempty"`
	CurrentPhase  string     `json:"current_phase,omitempty"`
	Progress      int        `gorm:"default:0" json:"progress"`
	FindingsCount int        `gorm:"default:0" json:"findings_count"`
	VerifiedCount int        `gorm:"default:0" json:"verified_count"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	CreatedBy     string     `gorm:"type:uuid;index;not null" json:"created_by"`
	CreatedAt     time.Time  `json:"created_at"`
	Project       *Project   `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
}

func (at *AgentTask) BeforeCreate(tx *gorm.DB) error {
	if at.ID == "" {
		at.ID = uuid.New().String()
	}
	return nil
}
