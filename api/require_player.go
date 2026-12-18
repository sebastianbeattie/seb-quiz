package api

import (
	"sebtitle/utils"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const playerIDKey = "playerID"

func (s *SebQuizServer) RequirePlayer(c fiber.Ctx) error {
	token, ok := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
	if !ok || token == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "UnauthorisedError", "detail": "missing player token",
		})
	}
	id, err := uuid.Parse(token)
	if err != nil {
		return utils.BadRequest(err, c)
	}
	c.Locals(playerIDKey, id)
	return c.Next()
}
