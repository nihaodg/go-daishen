package handler

import (
	"deepaudit-go/internal/middleware"
	"deepaudit-go/internal/model"
	"deepaudit-go/internal/repository"
	"deepaudit-go/pkg/response"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  *model.User `json:"user"`
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Email == "" || req.Password == "" {
		return response.BadRequest(c, "Email and password are required")
	}

	var existingUser model.User
	if err := repository.GetDB().Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return response.BadRequest(c, "Email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return response.InternalError(c, "Failed to hash password")
	}

	user := model.User{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
		Role:         "member",
	}

	if err := repository.GetDB().Create(&user).Error; err != nil {
		return response.InternalError(c, "Failed to create user")
	}

	token, err := middleware.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return response.InternalError(c, "Failed to generate token")
	}

	return response.Success(c, AuthResponse{
		Token: token,
		User:  &user,
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	var user model.User
	if err := repository.GetDB().Where("email = ?", req.Email).First(&user).Error; err != nil {
		return response.Unauthorized(c, "Invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return response.Unauthorized(c, "Invalid email or password")
	}

	token, err := middleware.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return response.InternalError(c, "Failed to generate token")
	}

	return response.Success(c, AuthResponse{
		Token: token,
		User:  &user,
	})
}

func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var user model.User
	if err := repository.GetDB().First(&user, "id = ?", userID).Error; err != nil {
		return response.NotFound(c, "User not found")
	}

	return response.Success(c, user)
}

func (h *AuthHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	delete(updates, "id")
	delete(updates, "email")
	delete(updates, "password_hash")
	delete(updates, "role")
	delete(updates, "created_at")

	if err := repository.GetDB().Model(&model.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		return response.InternalError(c, "Failed to update profile")
	}

	var user model.User
	repository.GetDB().First(&user, "id = ?", userID)
	return response.Success(c, user)
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	var req ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	var user model.User
	if err := repository.GetDB().First(&user, "id = ?", userID).Error; err != nil {
		return response.NotFound(c, "User not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return response.BadRequest(c, "Current password is incorrect")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return response.InternalError(c, "Failed to hash password")
	}

	if err := repository.GetDB().Model(&user).Update("password_hash", string(hashedPassword)).Error; err != nil {
		return response.InternalError(c, "Failed to update password")
	}

	return response.SuccessWithMessage(c, "Password changed successfully", nil)
}
