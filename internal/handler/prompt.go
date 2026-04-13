package handler

import (
	"deepaudit-go/internal/model"
	"deepaudit-go/internal/repository"
	"deepaudit-go/pkg/response"
	"encoding/json"

	"github.com/gofiber/fiber/v2"
)

type PromptHandler struct{}

func NewPromptHandler() *PromptHandler {
	return &PromptHandler{}
}

type CreatePromptRequest struct {
	Name         string            `json:"name"`
	Description  string            `json:"description,omitempty"`
	TemplateType string            `json:"template_type,omitempty"`
	ContentZH    string            `json:"content_zh,omitempty"`
	ContentEN    string            `json:"content_en,omitempty"`
	Variables    map[string]string `json:"variables,omitempty"`
	IsDefault    bool              `json:"is_default,omitempty"`
	IsActive     bool              `json:"is_active,omitempty"`
	SortOrder    int               `json:"sort_order,omitempty"`
}

func (h *PromptHandler) GetPrompts(c *fiber.Ctx) error {
	templateType := c.Query("template_type")
	isActive := c.Query("is_active")

	var prompts []model.PromptTemplate
	query := repository.GetDB().Model(&model.PromptTemplate{})

	if templateType != "" {
		query = query.Where("template_type = ?", templateType)
	}
	if isActive != "" {
		query = query.Where("is_active = ?", isActive == "true")
	}

	if err := query.Order("sort_order ASC, created_at DESC").Find(&prompts).Error; err != nil {
		return response.InternalError(c, "Failed to fetch prompts")
	}

	return response.Success(c, prompts)
}

func (h *PromptHandler) GetPrompt(c *fiber.Ctx) error {
	promptID := c.Params("id")

	var prompt model.PromptTemplate
	if err := repository.GetDB().First(&prompt, "id = ?", promptID).Error; err != nil {
		return response.NotFound(c, "Prompt template not found")
	}

	return response.Success(c, prompt)
}

func (h *PromptHandler) CreatePrompt(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req CreatePromptRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Name == "" {
		return response.BadRequest(c, "Name is required")
	}

	variablesJSON := "{}"
	if req.Variables != nil {
		variablesMap, _ := toJSON(req.Variables)
		variablesJSON = variablesMap
	}

	prompt := model.PromptTemplate{
		Name:         req.Name,
		Description:  req.Description,
		TemplateType: req.TemplateType,
		ContentZH:    req.ContentZH,
		ContentEN:    req.ContentEN,
		Variables:    variablesJSON,
		IsDefault:    req.IsDefault,
		IsSystem:     false,
		IsActive:     req.IsActive,
		SortOrder:    req.SortOrder,
		CreatedBy:    userID,
	}

	if err := repository.GetDB().Create(&prompt).Error; err != nil {
		return response.InternalError(c, "Failed to create prompt")
	}

	return response.Success(c, prompt)
}

func (h *PromptHandler) UpdatePrompt(c *fiber.Ctx) error {
	promptID := c.Params("id")

	var prompt model.PromptTemplate
	if err := repository.GetDB().First(&prompt, "id = ?", promptID).Error; err != nil {
		return response.NotFound(c, "Prompt template not found")
	}

	if prompt.IsSystem {
		return response.Forbidden(c, "Cannot modify system prompt template")
	}

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	delete(updates, "id")
	delete(updates, "is_system")
	delete(updates, "created_by")
	delete(updates, "created_at")

	if variables, ok := updates["variables"].(map[string]interface{}); ok {
		variablesJSON, _ := toJSON(variables)
		updates["variables"] = variablesJSON
	}

	if err := repository.GetDB().Model(&prompt).Updates(updates).Error; err != nil {
		return response.InternalError(c, "Failed to update prompt")
	}

	repository.GetDB().First(&prompt, "id = ?", promptID)
	return response.Success(c, prompt)
}

func (h *PromptHandler) DeletePrompt(c *fiber.Ctx) error {
	promptID := c.Params("id")

	var prompt model.PromptTemplate
	if err := repository.GetDB().First(&prompt, "id = ?", promptID).Error; err != nil {
		return response.NotFound(c, "Prompt template not found")
	}

	if prompt.IsSystem {
		return response.Forbidden(c, "Cannot delete system prompt template")
	}

	prompt.IsActive = false
	repository.GetDB().Model(&prompt).Update("is_active", false)

	return response.SuccessWithMessage(c, "Prompt template deleted successfully", nil)
}

func (h *PromptHandler) SetDefaultPrompt(c *fiber.Ctx) error {
	promptID := c.Params("id")

	var prompt model.PromptTemplate
	if err := repository.GetDB().First(&prompt, "id = ?", promptID).Error; err != nil {
		return response.NotFound(c, "Prompt template not found")
	}

	repository.GetDB().Model(&model.PromptTemplate{}).Where("is_default = ?", true).Update("is_default", false)

	prompt.IsDefault = true
	repository.GetDB().Model(&prompt).Update("is_default", true)

	return response.SuccessWithMessage(c, "Default prompt updated successfully", nil)
}

func (h *PromptHandler) TestPrompt(c *fiber.Ctx) error {
	var req struct {
		Content        string `json:"content"`
		Language       string `json:"language"`
		Code           string `json:"code"`
		OutputLanguage string `json:"output_language,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	return response.Success(c, fiber.Map{
		"success":        true,
		"result":         fiber.Map{},
		"execution_time": 0.1,
	})
}

func toJSON(v interface{}) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "{}", err
	}
	return string(data), nil
}
