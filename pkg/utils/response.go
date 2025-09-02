package utils

import (
	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    any        `json:"data,omitempty"`
	Error   string     `json:"error,omitempty"`
}

func SendSuccess(c *fiber.Ctx, message string, data any) error {
	return c.JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func SendError(c *fiber.Ctx, message string, statusCode int) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Error:   message,
	})
}
