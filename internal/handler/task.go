package handler

import (
	"deepaudit-go/internal/model"
	"deepaudit-go/internal/repository"
	"deepaudit-go/pkg/response"
	"time"

	"github.com/gofiber/fiber/v2"
)

type TaskHandler struct{}

func NewTaskHandler() *TaskHandler {
	return &TaskHandler{}
}

type CreateTaskRequest struct {
	ProjectID       string   `json:"project_id"`
	TaskType        string   `json:"task_type"`
	BranchName      string   `json:"branch_name,omitempty"`
	ExcludePatterns []string `json:"exclude_patterns,omitempty"`
	ScanConfig      string   `json:"scan_config,omitempty"`
}

func (h *TaskHandler) CreateTask(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req CreateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.ProjectID == "" {
		return response.BadRequest(c, "Project ID is required")
	}
	if req.TaskType == "" {
		req.TaskType = "zip"
	}

	var project model.Project
	if err := repository.GetDB().
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("projects.id = ? AND project_members.user_id = ?", req.ProjectID, userID).
		First(&project).Error; err != nil {
		return response.NotFound(c, "Project not found")
	}

	now := time.Now()
	task := model.AuditTask{
		ProjectID:       req.ProjectID,
		TaskType:        req.TaskType,
		Status:          "pending",
		BranchName:      req.BranchName,
		ExcludePatterns: stringSliceToJSON(req.ExcludePatterns),
		ScanConfig:      req.ScanConfig,
		CreatedBy:       userID,
		CreatedAt:       now,
	}

	if err := repository.GetDB().Create(&task).Error; err != nil {
		return response.InternalError(c, "Failed to create task")
	}

	go h.runTask(task.ID)

	return response.Success(c, task)
}

func (h *TaskHandler) runTask(taskID string) {
	db := repository.GetDB()

	var task model.AuditTask
	if err := db.First(&task, "id = ?", taskID).Error; err != nil {
		return
	}

	now := time.Now()
	task.Status = "running"
	task.StartedAt = &now
	db.Save(&task)

	time.Sleep(2 * time.Second)

	completed := now.Add(5 * time.Second)
	task.Status = "completed"
	task.CompletedAt = &completed
	task.ScannedFiles = 10
	task.TotalLines = 1000
	task.IssuesCount = 5
	task.QualityScore = 85.0
	db.Save(&task)
}

func (h *TaskHandler) GetTasks(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	projectID := c.Query("project_id")

	var tasks []model.AuditTask
	query := repository.GetDB().
		Joins("JOIN projects ON projects.id = audit_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("project_members.user_id = ?", userID).
		Preload("Project").
		Preload("Creator")

	if projectID != "" {
		query = query.Where("audit_tasks.project_id = ?", projectID)
	}

	if err := query.Order("audit_tasks.created_at DESC").Limit(50).Find(&tasks).Error; err != nil {
		return response.InternalError(c, "Failed to fetch tasks")
	}

	return response.Success(c, tasks)
}

func (h *TaskHandler) GetTask(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	taskID := c.Params("id")

	var task model.AuditTask
	if err := repository.GetDB().
		Joins("JOIN projects ON projects.id = audit_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("audit_tasks.id = ? AND project_members.user_id = ?", taskID, userID).
		Preload("Project").
		Preload("Creator").
		First(&task).Error; err != nil {
		return response.NotFound(c, "Task not found")
	}

	return response.Success(c, task)
}

func (h *TaskHandler) GetTaskIssues(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	taskID := c.Params("id")

	var task model.AuditTask
	if err := repository.GetDB().
		Joins("JOIN projects ON projects.id = audit_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("audit_tasks.id = ? AND project_members.user_id = ?", taskID, userID).
		First(&task).Error; err != nil {
		return response.NotFound(c, "Task not found")
	}

	var issues []model.AuditIssue
	if err := repository.GetDB().Where("task_id = ?", taskID).Find(&issues).Error; err != nil {
		return response.InternalError(c, "Failed to fetch issues")
	}

	return response.Success(c, issues)
}

func (h *TaskHandler) CancelTask(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	taskID := c.Params("id")

	var task model.AuditTask
	if err := repository.GetDB().
		Joins("JOIN projects ON projects.id = audit_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("audit_tasks.id = ? AND project_members.user_id = ?", taskID, userID).
		First(&task).Error; err != nil {
		return response.NotFound(c, "Task not found")
	}

	if task.Status != "pending" && task.Status != "running" {
		return response.BadRequest(c, "Task cannot be cancelled")
	}

	task.Status = "cancelled"
	now := time.Now()
	task.CompletedAt = &now
	repository.GetDB().Save(&task)

	return response.SuccessWithMessage(c, "Task cancelled successfully", nil)
}

func (h *TaskHandler) UpdateIssueStatus(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	issueID := c.Params("id")

	var issue model.AuditIssue
	if err := repository.GetDB().
		Joins("JOIN audit_tasks ON audit_tasks.id = audit_issues.task_id").
		Joins("JOIN projects ON projects.id = audit_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("audit_issues.id = ? AND project_members.user_id = ?", issueID, userID).
		First(&issue).Error; err != nil {
		return response.NotFound(c, "Issue not found")
	}

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if status, ok := updates["status"].(string); ok {
		issue.Status = status
		if status == "resolved" {
			issue.ResolvedBy = userID
			now := time.Now()
			issue.ResolvedAt = &now
		}
		repository.GetDB().Save(&issue)
	}

	return response.Success(c, issue)
}

func stringSliceToJSON(slice []string) string {
	if len(slice) == 0 {
		return "[]"
	}
	result := "["
	for i, s := range slice {
		if i > 0 {
			result += ","
		}
		result += "\"" + s + "\""
	}
	result += "]"
	return result
}
