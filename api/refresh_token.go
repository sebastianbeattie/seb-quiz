package api

import (
	"sebtitle/utils"

	"github.com/gofiber/fiber/v3"
)

// RefreshToken issues a new admin JWT to a caller that still holds a valid one.
func (s *SebQuizServer) RefreshToken(c fiber.Ctx) error {
	token, expires, err := s.Auth.IssueToken()
	if err != nil {
		return utils.InternalServerError(err, c)
	}
	return c.JSON(fiber.Map{"token": token, "expires_at": expires})
}
