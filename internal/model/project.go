package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProjectSourceType string
type RepositoryPlatform string

const (
	SourceTypeRepository RepositoryPlatform = "repository"
	SourceTypeZip        RepositoryPlatform = "zip"
)

type Project struct {
	ID                   string             `gorm:"type:uuid;primary_key" json:"id"`
	Name                 string             `gorm:"not null" json:"name"`
	Description          string             `json:"description,omitempty"`
	SourceType           RepositoryPlatform `gorm:"not null" json:"source_type"`
	RepositoryURL        string             `json:"repository_url,omitempty"`
	RepositoryType       RepositoryPlatform `json:"repository_type,omitempty"`
	DefaultBranch        string             `gorm:"default:main" json:"default_branch"`
	ProgrammingLanguages string             `json:"programming_languages,omitempty"`
	OwnerID              string             `gorm:"type:uuid;index;not null" json:"owner_id"`
	IsActive             bool               `gorm:"default:true" json:"is_active"`
	CreatedAt            time.Time          `json:"created_at"`
	UpdatedAt            time.Time          `json:"updated_at"`
	Owner                *User              `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
}

func (p *Project) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

type ProjectMember struct {
	ID          string    `gorm:"type:uuid;primary_key" json:"id"`
	ProjectID   string    `gorm:"type:uuid;index;not null" json:"project_id"`
	UserID      string    `gorm:"type:uuid;index;not null" json:"user_id"`
	Role        string    `gorm:"default:viewer" json:"role"`
	Permissions string    `json:"permissions,omitempty"`
	JoinedAt    time.Time `json:"joined_at"`
	CreatedAt   time.Time `json:"created_at"`
	User        *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Project     *Project  `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
}

func (pm *ProjectMember) BeforeCreate(tx *gorm.DB) error {
	if pm.ID == "" {
		pm.ID = uuid.New().String()
	}
	return nil
}
