package router

import (
	"deepaudit-go/internal/handler"
	"deepaudit-go/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRouter() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "DeepAudit Go",
	})

	middleware.SetupMiddleware(app)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "deepaudit-go",
		})
	})

	api := app.Group("/api/v1")

	authHandler := handler.NewAuthHandler()
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/profile", middleware.AuthRequired(), authHandler.GetProfile)
	auth.Put("/profile", middleware.AuthRequired(), authHandler.UpdateProfile)
	auth.Post("/change-password", middleware.AuthRequired(), authHandler.ChangePassword)

	scanHandler := handler.NewScanHandler()
	scan := api.Group("/scan", middleware.AuthRequired())
	scan.Post("/instant", scanHandler.InstantAnalysis)
	scan.Get("/instant/history", scanHandler.GetAnalysisHistory)
	scan.Delete("/instant/history/:id", scanHandler.DeleteAnalysis)
	scan.Delete("/instant/history", scanHandler.DeleteAllAnalysis)
	scan.Get("/instant/history/:id/report/pdf", scanHandler.ExportAnalysisPDF)

	projectHandler := handler.NewProjectHandler()
	projects := api.Group("/projects", middleware.AuthRequired())
	projects.Post("/", projectHandler.CreateProject)
	projects.Get("/", projectHandler.GetProjects)
	projects.Get("/:id", projectHandler.GetProject)
	projects.Put("/:id", projectHandler.UpdateProject)
	projects.Delete("/:id", projectHandler.DeleteProject)
	projects.Get("/:id/stats", projectHandler.GetProjectStats)

	taskHandler := handler.NewTaskHandler()
	tasks := api.Group("/tasks", middleware.AuthRequired())
	tasks.Post("/", taskHandler.CreateTask)
	tasks.Get("/", taskHandler.GetTasks)
	tasks.Get("/:id", taskHandler.GetTask)
	tasks.Get("/:id/issues", taskHandler.GetTaskIssues)
	tasks.Post("/:id/cancel", taskHandler.CancelTask)
	tasks.Put("/issues/:id/status", taskHandler.UpdateIssueStatus)

	agentTaskHandler := handler.NewAgentTaskHandler()
	agentTasks := api.Group("/agent-tasks", middleware.AuthRequired())
	agentTasks.Post("/", agentTaskHandler.CreateTask)
	agentTasks.Get("/", agentTaskHandler.GetTasks)
	agentTasks.Get("/:id", agentTaskHandler.GetTask)
	agentTasks.Get("/:id/findings", agentTaskHandler.GetTaskFindings)
	agentTasks.Post("/quick-scan", agentTaskHandler.RunQuickScan)

	ruleHandler := handler.NewRuleHandler()
	rules := api.Group("/rules", middleware.AuthRequired())
	rules.Get("/", ruleHandler.GetRules)
	rules.Get("/:id", ruleHandler.GetRule)
	rules.Post("/", ruleHandler.CreateRule)
	rules.Put("/:id", ruleHandler.UpdateRule)
	rules.Delete("/:id", ruleHandler.DeleteRule)

	promptHandler := handler.NewPromptHandler()
	prompts := api.Group("/prompts", middleware.AuthRequired())
	prompts.Get("/", promptHandler.GetPrompts)
	prompts.Get("/:id", promptHandler.GetPrompt)
	prompts.Post("/", promptHandler.CreatePrompt)
	prompts.Put("/:id", promptHandler.UpdatePrompt)
	prompts.Delete("/:id", promptHandler.DeletePrompt)
	prompts.Post("/:id/set-default", promptHandler.SetDefaultPrompt)
	prompts.Post("/test", promptHandler.TestPrompt)

	return app
}
