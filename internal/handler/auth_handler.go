package handler

import (
	"backend-server/internal/model"
	"backend-server/internal/service"
	"backend-server/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		return utils.SendError(c, "Missing required fields", fiber.StatusBadRequest)
	}

	err := h.authService.Register(&req)
	if err != nil {
		if err.Error() == "email already exists" {
			return utils.SendError(c, "Email already exists", fiber.StatusConflict)
		}
		return utils.SendError(c, "Registration failed", fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "User registered successfully", nil)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.Email == "" || req.Password == "" {
		return utils.SendError(c, "Missing required fields", fiber.StatusBadRequest)
	}

	token, err := h.authService.Login(&req)
	if err != nil {
		if err.Error() == "invalid credentials" {
			return utils.SendError(c, "Invalid email or password", fiber.StatusUnauthorized)
		}
		return utils.SendError(c, "Login failed", fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Login successful", fiber.Map{
		"token": token,
	})
}

func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		return utils.SendError(c, "Failed to get user profile", fiber.StatusInternalServerError)
	}
	if user == nil {
		return utils.SendError(c, "User not found", fiber.StatusNotFound)
	}

	return utils.SendSuccess(c, "Profile retrieved successfully", user)
}

func (h *AuthHandler) SearchUsers(c *fiber.Ctx) error {
	query := c.Query("query")
	if query == "" {
		return utils.SendError(c, "Search query is required", fiber.StatusBadRequest)
	}

	users, err := h.authService.SearchUsers(query)
	if err != nil {
		return utils.SendError(c, "Search failed", fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Users found", users)
}
