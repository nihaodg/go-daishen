package handler

import (
	"bytes"
	"deepaudit-go/internal/config"
	"deepaudit-go/internal/model"
	"deepaudit-go/internal/repository"
	"deepaudit-go/internal/service/llm"
	"deepaudit-go/pkg/response"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jung-kurt/gofpdf"
)

type ScanHandler struct {
	llmService *llm.LLMService
}

func NewScanHandler() *ScanHandler {
	cfg := config.LoadConfigFromEnv()
	return &ScanHandler{
		llmService: llm.NewLLMService(&cfg.LLM),
	}
}

type InstantAnalysisRequest struct {
	Code             string `json:"code"`
	Language         string `json:"language"`
	PromptTemplateID string `json:"prompt_template_id,omitempty"`
}

type InstantAnalysisResponse struct {
	Issues       []llm.Issue `json:"issues"`
	QualityScore float64     `json:"quality_score"`
	Summary      llm.Summary `json:"summary"`
	Metrics      llm.Metrics `json:"metrics"`
	AnalysisID   string      `json:"analysis_id"`
	AnalysisTime float64     `json:"analysis_time"`
}

func (h *ScanHandler) InstantAnalysis(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req InstantAnalysisRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Code == "" {
		return response.BadRequest(c, "Code is required")
	}
	if req.Language == "" {
		req.Language = "unknown"
	}

	startTime := time.Now()

	result, err := h.llmService.AnalyzeCodeWithRules(req.Code, req.Language, "", req.PromptTemplateID)
	if err != nil {
		return response.InternalError(c, "Analysis failed: "+err.Error())
	}

	analysisTime := time.Since(startTime).Seconds()

	resultJSON, _ := json.Marshal(result)
	analysis := model.InstantAnalysis{
		UserID:         userID,
		Language:       req.Language,
		CodeContent:    "",
		AnalysisResult: string(resultJSON),
		IssuesCount:    len(result.Issues),
		QualityScore:   result.QualityScore,
		AnalysisTime:   analysisTime,
	}

	if err := repository.GetDB().Create(&analysis).Error; err != nil {
		return response.InternalError(c, "Failed to save analysis")
	}

	return response.Success(c, InstantAnalysisResponse{
		Issues:       result.Issues,
		QualityScore: result.QualityScore,
		Summary:      result.Summary,
		Metrics:      result.Metrics,
		AnalysisID:   analysis.ID,
		AnalysisTime: analysisTime,
	})
}

func (h *ScanHandler) GetAnalysisHistory(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var analyses []model.InstantAnalysis
	if err := repository.GetDB().
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(20).
		Find(&analyses).Error; err != nil {
		return response.InternalError(c, "Failed to fetch history")
	}

	return response.Success(c, analyses)
}

func (h *ScanHandler) DeleteAnalysis(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	analysisID := c.Params("id")

	var analysis model.InstantAnalysis
	if err := repository.GetDB().
		Where("id = ? AND user_id = ?", analysisID, userID).
		First(&analysis).Error; err != nil {
		return response.NotFound(c, "Analysis not found")
	}

	if err := repository.GetDB().Delete(&analysis).Error; err != nil {
		return response.InternalError(c, "Failed to delete analysis")
	}

	return response.SuccessWithMessage(c, "Analysis deleted successfully", nil)
}

func (h *ScanHandler) DeleteAllAnalysis(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	if err := repository.GetDB().
		Where("user_id = ?", userID).
		Delete(&model.InstantAnalysis{}).Error; err != nil {
		return response.InternalError(c, "Failed to delete all analyses")
	}

	return response.SuccessWithMessage(c, "All analyses deleted successfully", nil)
}

func (h *ScanHandler) ExportAnalysisPDF(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	analysisID := c.Params("id")

	var analysis model.InstantAnalysis
	if err := repository.GetDB().
		Where("id = ? AND user_id = ?", analysisID, userID).
		First(&analysis).Error; err != nil {
		return response.NotFound(c, "Analysis not found")
	}

	var result llm.AnalysisResult
	if err := json.Unmarshal([]byte(analysis.AnalysisResult), &result); err != nil {
		return response.InternalError(c, "Failed to parse analysis result")
	}

	pdfBytes := generatePDF(analysis, result)

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "attachment; filename=instant-analysis-"+analysis.Language+"-"+analysis.ID[:8]+".pdf")
	return c.Send(pdfBytes)
}

func generatePDF(analysis model.InstantAnalysis, result llm.AnalysisResult) []byte {
	pdf := gofpdf.New("P", "mm", "A4", "")

	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 10, "DeepAudit - Instant Analysis Report")
	pdf.Ln(15)

	pdf.SetFont("Arial", "", 10)
	pdf.Cell(0, 6, "Language: "+analysis.Language)
	pdf.Ln(5)
	pdf.Cell(0, 6, "Analysis Time: "+time.Now().Format("2006-01-02 15:04:05"))
	pdf.Ln(5)
	pdf.Cell(0, 6, "Issues Found: "+strconv.Itoa(result.Summary.TotalIssues))
	pdf.Ln(5)
	pdf.Cell(0, 6, "Quality Score: "+fmt.Sprintf("%.2f", result.QualityScore))
	pdf.Ln(15)

	if len(result.Issues) > 0 {
		pdf.SetFont("Arial", "B", 14)
		pdf.Cell(0, 10, "Issues")
		pdf.Ln(10)

		for i, issue := range result.Issues {
			pdf.SetFont("Arial", "B", 11)
			pdf.Cell(0, 6, fmt.Sprintf("%d. %s [%s]", i+1, issue.Title, issue.Severity))
			pdf.Ln(6)
			pdf.SetFont("Arial", "", 10)
			pdf.MultiCell(0, 5, "Type: "+issue.Type, "", "", false)
			pdf.MultiCell(0, 5, "Description: "+issue.Description, "", "", false)
			pdf.MultiCell(0, 5, "Suggestion: "+issue.Suggestion, "", "", false)
			if issue.CodeSnippet != "" {
				pdf.SetFont("Courier", "", 8)
				pdf.MultiCell(0, 4, "Code: "+issue.CodeSnippet, "", "", false)
			}
			pdf.Ln(5)
		}
	}

	var buf bytes.Buffer
	pdf.Output(&buf)
	return buf.Bytes()
}
