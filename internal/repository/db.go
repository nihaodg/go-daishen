package repository

import (
	"deepaudit-go/internal/config"
	"deepaudit-go/internal/model"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(cfg *config.DatabaseConfig) error {
	var err error
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connected successfully")
	return nil
}

func AutoMigrate() error {
	return DB.AutoMigrate(
		&model.User{},
		&model.UserConfig{},
		&model.Project{},
		&model.ProjectMember{},
		&model.InstantAnalysis{},
		&model.AuditTask{},
		&model.AuditIssue{},
		&model.AuditRule{},
		&model.PromptTemplate{},
		&model.AgentTask{},
	)
}

func CreateDefaultData() error {
	var count int64
	DB.Model(&model.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	defaultUser := model.User{
		Email:        "admin@deepaudit.local",
		PasswordHash: hashPassword("admin123"),
		FullName:     "Admin",
		Role:         "admin",
	}
	if err := DB.Create(&defaultUser).Error; err != nil {
		return err
	}

	defaultPrompt := model.PromptTemplate{
		Name:         "Default Security Analysis",
		Description:  "Default prompt template for security analysis",
		TemplateType: "security",
		ContentZH:    "你是一个专业的代码安全审计专家。请分析以下{{.Language}}代码，找出潜在的安全问题。\n\n代码:\n```{{.Language}}\n{{.Code}}\n```\n\n请以JSON格式返回分析结果。",
		ContentEN:    "You are a professional code security audit expert. Please analyze the following {{.Language}} code and identify potential security issues.\n\nCode:\n```{{.Language}}\n{{.Code}}\n```\n\nPlease return the analysis result in JSON format.",
		Variables:    `{"Language": "programming language", "Code": "code to analyze"}`,
		IsDefault:    true,
		IsSystem:     true,
		IsActive:     true,
		SortOrder:    1,
	}
	if err := DB.Create(&defaultPrompt).Error; err != nil {
		return err
	}

	rules := []model.AuditRule{
		{Name: "SQL Injection", Description: "Detect potential SQL injection vulnerabilities", RuleType: "sql_injection", Severity: "high"},
		{Name: "XSS", Description: "Detect potential cross-site scripting vulnerabilities", RuleType: "xss", Severity: "high"},
		{Name: "Command Injection", Description: "Detect potential command injection vulnerabilities", RuleType: "command_injection", Severity: "critical"},
		{Name: "Path Traversal", Description: "Detect potential path traversal vulnerabilities", RuleType: "path_traversal", Severity: "medium"},
		{Name: "Hardcoded Secret", Description: "Detect hardcoded passwords or API keys", RuleType: "hardcoded_secret", Severity: "high"},
	}
	for i := range rules {
		rules[i].IsActive = true
		if err := DB.Create(&rules[i]).Error; err != nil {
			return err
		}
	}

	log.Println("Default data created successfully")
	return nil
}

func GetDB() *gorm.DB {
	return DB
}

func CloseDB() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
