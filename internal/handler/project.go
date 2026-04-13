package handler

import (
	"deepaudit-go/internal/model"
	"deepaudit-go/internal/repository"
	"deepaudit-go/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type ProjectHandler struct{}

func NewProjectHandler() *ProjectHandler {
	return &ProjectHandler{}
}

type CreateProjectRequest struct {
	Name                 string `json:"name"`
	Description          string `json:"description,omitempty"`
	SourceType           string `json:"source_type"`
	RepositoryURL        string `json:"repository_url,omitempty"`
	RepositoryType       string `json:"repository_type,omitempty"`
	DefaultBranch        string `json:"default_branch,omitempty"`
	ProgrammingLanguages string `json:"programming_languages,omitempty"`
}

func (h *ProjectHandler) CreateProject(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Name == "" {
		return response.BadRequest(c, "Project name is required")
	}
	if req.SourceType == "" {
		req.SourceType = "zip"
	}
	if req.DefaultBranch == "" {
		req.DefaultBranch = "main"
	}

	project := model.Project{
		Name:                 req.Name,
		Description:          req.Description,
		SourceType:           model.RepositoryPlatform(req.SourceType),
		RepositoryURL:        req.RepositoryURL,
		RepositoryType:       model.RepositoryPlatform(req.RepositoryType),
		DefaultBranch:        req.DefaultBranch,
		ProgrammingLanguages: req.ProgrammingLanguages,
		OwnerID:              userID,
		IsActive:             true,
	}

	if err := repository.GetDB().Create(&project).Error; err != nil {
		return response.InternalError(c, "Failed to create project")
	}

	member := model.ProjectMember{
		ProjectID:   project.ID,
		UserID:      userID,
		Role:        "owner",
		Permissions: "all",
	}
	repository.GetDB().Create(&member)

	return response.Success(c, project)
}

func (h *ProjectHandler) GetProjects(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var projects []model.Project
	if err := repository.GetDB().
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("project_members.user_id = ? AND projects.is_active = ?", userID, true).
		Preload("Owner").
		Find(&projects).Error; err != nil {
		return response.InternalError(c, "Failed to fetch projects")
	}

	return response.Success(c, projects)
}

func (h *ProjectHandler) GetProject(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	projectID := c.Params("id")

	var project model.Project
	if err := repository.GetDB().
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("projects.id = ? AND project_members.user_id = ?", projectID, userID).
		Preload("Owner").
		First(&project).Error; err != nil {
		return response.NotFound(c, "Project not found")
	}

	return response.Success(c, project)
}

func (h *ProjectHandler) UpdateProject(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	projectID := c.Params("id")

	var project model.Project
	if err := repository.GetDB().
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("projects.id = ? AND project_members.user_id = ? AND project_members.role IN ?", projectID, userID, []string{"owner", "admin"}).
		First(&project).Error; err != nil {
		return response.Forbidden(c, "No permission to update this project")
	}

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	delete(updates, "id")
	delete(updates, "owner_id")
	delete(updates, "created_at")

	if err := repository.GetDB().Model(&project).Updates(updates).Error; err != nil {
		return response.InternalError(c, "Failed to update project")
	}

	repository.GetDB().First(&project, "id = ?", projectID)
	return response.Success(c, project)
}

func (h *ProjectHandler) DeleteProject(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	projectID := c.Params("id")

	var project model.Project
	if err := repository.GetDB().
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("projects.id = ? AND project_members.user_id = ? AND project_members.role = ?", projectID, userID, "owner").
		First(&project).Error; err != nil {
		return response.Forbidden(c, "Only owner can delete the project")
	}

	project.IsActive = false
	repository.GetDB().Model(&project).Update("is_active", false)

	return response.SuccessWithMessage(c, "Project deleted successfully", nil)
}

func (h *ProjectHandler) GetProjectStats(c *fiber.Ctx) error {
	projectID := c.Params("id")

	var totalTasks int64
	var completedTasks int64
	var totalIssues int64
	var resolvedIssues int64
	var avgQualityScore float64

	repository.GetDB().Model(&model.AuditTask{}).Where("project_id = ?", projectID).Count(&totalTasks)
	repository.GetDB().Model(&model.AuditTask{}).Where("project_id = ? AND status = ?", projectID, "completed").Count(&completedTasks)
	repository.GetDB().Model(&model.AuditIssue{}).Where("task_id IN (SELECT id FROM audit_tasks WHERE project_id = ?)", projectID).Count(&totalIssues)
	repository.GetDB().Model(&model.AuditIssue{}).Where("task_id IN (SELECT id FROM audit_tasks WHERE project_id = ?) AND status = ?", projectID, "resolved").Count(&resolvedIssues)

	repository.GetDB().Model(&model.AuditTask{}).
		Where("project_id = ? AND status = ?", projectID, "completed").
		Select("COALESCE(AVG(quality_score), 0)").Scan(&avgQualityScore)

	return response.Success(c, fiber.Map{
		"total_tasks":       totalTasks,
		"completed_tasks":   completedTasks,
		"total_issues":      totalIssues,
		"resolved_issues":   resolvedIssues,
		"avg_quality_score": avgQualityScore,
	})
}
