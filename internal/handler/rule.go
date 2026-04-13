package handler

import (
	"deepaudit-go/internal/model"
	"deepaudit-go/internal/repository"
	"deepaudit-go/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type RuleHandler struct{}

func NewRuleHandler() *RuleHandler {
	return &RuleHandler{}
}

type CreateRuleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	RuleType    string `json:"rule_type"`
	Language    string `json:"language,omitempty"`
	Pattern     string `json:"pattern,omitempty"`
	Severity    string `json:"severity,omitempty"`
	IsActive    bool   `json:"is_active,omitempty"`
}

func (h *RuleHandler) GetRules(c *fiber.Ctx) error {
	var rules []model.AuditRule
	if err := repository.GetDB().Where("is_active = ?", true).Find(&rules).Error; err != nil {
		return response.InternalError(c, "Failed to fetch rules")
	}
	return response.Success(c, rules)
}

func (h *RuleHandler) GetRule(c *fiber.Ctx) error {
	ruleID := c.Params("id")

	var rule model.AuditRule
	if err := repository.GetDB().First(&rule, "id = ?", ruleID).Error; err != nil {
		return response.NotFound(c, "Rule not found")
	}

	return response.Success(c, rule)
}

func (h *RuleHandler) CreateRule(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req CreateRuleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Name == "" || req.RuleType == "" {
		return response.BadRequest(c, "Name and rule type are required")
	}

	severity := req.Severity
	if severity == "" {
		severity = "medium"
	}

	rule := model.AuditRule{
		Name:        req.Name,
		Description: req.Description,
		RuleType:    req.RuleType,
		Language:    req.Language,
		Pattern:     req.Pattern,
		Severity:    severity,
		IsActive:    req.IsActive,
		CreatedBy:   userID,
	}

	if err := repository.GetDB().Create(&rule).Error; err != nil {
		return response.InternalError(c, "Failed to create rule")
	}

	return response.Success(c, rule)
}

func (h *RuleHandler) UpdateRule(c *fiber.Ctx) error {
	ruleID := c.Params("id")

	var rule model.AuditRule
	if err := repository.GetDB().First(&rule, "id = ?", ruleID).Error; err != nil {
		return response.NotFound(c, "Rule not found")
	}

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	delete(updates, "id")
	delete(updates, "created_by")
	delete(updates, "created_at")

	if err := repository.GetDB().Model(&rule).Updates(updates).Error; err != nil {
		return response.InternalError(c, "Failed to update rule")
	}

	repository.GetDB().First(&rule, "id = ?", ruleID)
	return response.Success(c, rule)
}

func (h *RuleHandler) DeleteRule(c *fiber.Ctx) error {
	ruleID := c.Params("id")

	var rule model.AuditRule
	if err := repository.GetDB().First(&rule, "id = ?", ruleID).Error; err != nil {
		return response.NotFound(c, "Rule not found")
	}

	rule.IsActive = false
	repository.GetDB().Model(&rule).Update("is_active", false)

	return response.SuccessWithMessage(c, "Rule deleted successfully", nil)
}
