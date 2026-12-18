package api

import (
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func (s *SebQuizServer) AdminStatusEndpoint(c fiber.Ctx) error {
	claims := c.Locals(adminClaimsKey).(*jwt.RegisteredClaims)
	return c.JSON(fiber.Map{
		"status":     "OK",
		"admin":      true,
		"expires_at": claims.ExpiresAt.Time,
	})
}
