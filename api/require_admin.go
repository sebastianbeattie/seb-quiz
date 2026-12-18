package api

import (
	"sebtitle/utils"
	"strings"

	"github.com/gofiber/fiber/v3"
)

const adminClaimsKey = "adminClaims"

func (s *SebQuizServer) RequireAdmin(c fiber.Ctx) error {
	header := c.Get(fiber.HeaderAuthorization)
	tokenString, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || tokenString == "" {
		return utils.Unauthorised("missing token", c)
	}

	claims, err := s.Auth.VerifyToken(tokenString)
	if err != nil {
		return utils.Unauthorised("invalid token", c)
	}

	c.Locals(adminClaimsKey, claims)
	return c.Next()
}
