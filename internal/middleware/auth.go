package middleware

import (
	"strings"

	"backend-server/internal/config"
	"backend-server/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return utils.SendError(c, "Missing authorization header", fiber.StatusUnauthorized)
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return utils.SendError(c, "Invalid authorization format", fiber.StatusUnauthorized)
		}

		userID, err := utils.ValidateJWT(tokenParts[1], config.AppConfig.JWTSecret)
		if err != nil {
			return utils.SendError(c, "Invalid token", fiber.StatusUnauthorized)
		}

		c.Locals("userID", userID)
		return c.Next()
	}
}
