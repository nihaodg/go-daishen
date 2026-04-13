package handler

import (
	agentpkg "deepaudit-go/internal/agent/agents"
	agentcore "deepaudit-go/internal/agent/core"
	"deepaudit-go/internal/config"
	"deepaudit-go/internal/model"
	"deepaudit-go/internal/repository"
	"deepaudit-go/internal/service/llm"
	"deepaudit-go/internal/service/scanner"
	"deepaudit-go/pkg/response"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
)

type AgentTaskHandler struct {
	orchestrator *agentpkg.OrchestratorAgent
	recon        *agentpkg.ReconAgent
	analysis     *agentpkg.AnalysisAgent
	verification *agentpkg.VerificationAgent
	scanner      *scanner.RuleEngine
}

func NewAgentTaskHandler() *AgentTaskHandler {
	cfg := config.LoadConfigFromEnv()
	llmService := llm.NewLLMService(&cfg.LLM)

	return &AgentTaskHandler{
		orchestrator: agentpkg.NewOrchestratorAgent(llmService),
		recon:        agentpkg.NewReconAgent(llmService),
		analysis:     agentpkg.NewAnalysisAgent(llmService),
		verification: agentpkg.NewVerificationAgent(llmService),
		scanner:      scanner.NewRuleEngine(),
	}
}

type CreateAgentTaskRequest struct {
	ProjectID   string `json:"project_id"`
	TaskType    string `json:"task_type"`
	Description string `json:"description,omitempty"`
}

type AgentTaskResponse struct {
	ID            string         `json:"id"`
	ProjectID     string         `json:"project_id"`
	Status        string         `json:"status"`
	CurrentPhase  string         `json:"current_phase,omitempty"`
	Progress      int            `json:"progress"`
	FindingsCount int            `json:"findings_count"`
	VerifiedCount int            `json:"verified_count"`
	CreatedAt     time.Time      `json:"created_at"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
	Project       *model.Project `json:"project,omitempty"`
}

func (h *AgentTaskHandler) CreateTask(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req CreateAgentTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.ProjectID == "" {
		return response.BadRequest(c, "Project ID is required")
	}

	project := model.Project{}
	if err := repository.GetDB().
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("projects.id = ? AND project_members.user_id = ?", req.ProjectID, userID).
		First(&project).Error; err != nil {
		return response.NotFound(c, "Project not found")
	}

	task := model.AgentTask{
		ProjectID:     req.ProjectID,
		Status:        string(agentcore.StatusPending),
		TaskConfig:    "{}",
		CurrentPhase:  "initialized",
		Progress:      0,
		FindingsCount: 0,
		VerifiedCount: 0,
		CreatedBy:     userID,
	}

	if err := repository.GetDB().Create(&task).Error; err != nil {
		return response.InternalError(c, "Failed to create task")
	}

	go h.runAgentTask(task.ID)

	return response.Success(c, AgentTaskResponse{
		ID:            task.ID,
		ProjectID:     task.ProjectID,
		Status:        task.Status,
		CurrentPhase:  task.CurrentPhase,
		Progress:      task.Progress,
		FindingsCount: task.FindingsCount,
		VerifiedCount: task.VerifiedCount,
		CreatedAt:     task.CreatedAt,
	})
}

func (h *AgentTaskHandler) runAgentTask(taskID string) {
	db := repository.GetDB()

	var task model.AgentTask
	if err := db.First(&task, "id = ?", taskID).Error; err != nil {
		return
	}

	now := time.Now()
	task.Status = string(agentcore.StatusRunning)
	task.StartedAt = &now
	db.Save(&task)

	input := map[string]interface{}{
		"project_id": task.ProjectID,
	}

	result, _ := h.orchestrator.Run(nil, input)

	findings := result.Findings
	if findings == nil {
		findings = []agentcore.Finding{}
	}

	verified := 0
	for i := range findings {
		if findings[i].Verified {
			verified++
		}
	}

	completed := time.Now()
	task.Status = string(agentcore.StatusCompleted)
	task.CompletedAt = &completed
	task.Progress = 100
	task.FindingsCount = len(findings)
	task.VerifiedCount = verified
	task.CurrentPhase = "completed"
	db.Save(&task)
}

func (h *AgentTaskHandler) GetTasks(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	projectID := c.Query("project_id")

	var tasks []model.AgentTask
	query := repository.GetDB().
		Joins("JOIN projects ON projects.id = agent_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("project_members.user_id = ?", userID)

	if projectID != "" {
		query = query.Where("agent_tasks.project_id = ?", projectID)
	}

	if err := query.Order("agent_tasks.created_at DESC").Limit(50).Find(&tasks).Error; err != nil {
		return response.InternalError(c, "Failed to fetch tasks")
	}

	responses := make([]AgentTaskResponse, len(tasks))
	for i, t := range tasks {
		responses[i] = AgentTaskResponse{
			ID:            t.ID,
			ProjectID:     t.ProjectID,
			Status:        t.Status,
			CurrentPhase:  t.CurrentPhase,
			Progress:      t.Progress,
			FindingsCount: t.FindingsCount,
			VerifiedCount: t.VerifiedCount,
			CreatedAt:     t.CreatedAt,
			CompletedAt:   t.CompletedAt,
		}
	}

	return response.Success(c, responses)
}

func (h *AgentTaskHandler) GetTask(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	taskID := c.Params("id")

	var task model.AgentTask
	if err := repository.GetDB().
		Joins("JOIN projects ON projects.id = agent_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("agent_tasks.id = ? AND project_members.user_id = ?", taskID, userID).
		Preload("Project").
		First(&task).Error; err != nil {
		return response.NotFound(c, "Task not found")
	}

	return response.Success(c, AgentTaskResponse{
		ID:            task.ID,
		ProjectID:     task.ProjectID,
		Status:        task.Status,
		CurrentPhase:  task.CurrentPhase,
		Progress:      task.Progress,
		FindingsCount: task.FindingsCount,
		VerifiedCount: task.VerifiedCount,
		CreatedAt:     task.CreatedAt,
		CompletedAt:   task.CompletedAt,
		Project:       task.Project,
	})
}

func (h *AgentTaskHandler) GetTaskFindings(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	taskID := c.Params("id")

	var task model.AgentTask
	if err := repository.GetDB().
		Joins("JOIN projects ON projects.id = agent_tasks.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("agent_tasks.id = ? AND project_members.user_id = ?", taskID, userID).
		First(&task).Error; err != nil {
		return response.NotFound(c, "Task not found")
	}

	findings := []agentcore.Finding{}
	if task.TaskConfig != "" {
		var config map[string]interface{}
		json.Unmarshal([]byte(task.TaskConfig), &config)
		if f, ok := config["findings"].([]agentcore.Finding); ok {
			findings = f
		}
	}

	return response.Success(c, findings)
}

func (h *AgentTaskHandler) RunQuickScan(c *fiber.Ctx) error {
	var req struct {
		Code     string `json:"code"`
		Language string `json:"language"`
	}

	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	result := h.scanner.ScanFile("input", req.Code)

	findings := make([]agentcore.Finding, 0)
	for _, f := range result.Findings {
		f.ID = ""
		f.CreatedAt = time.Now()
		findings = append(findings, f)
	}

	return response.Success(c, fiber.Map{
		"findings":   findings,
		"statistics": result.Statistics,
	})
}
