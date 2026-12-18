package api

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func (s *SebQuizServer) GetGameState(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	id := c.Locals(playerIDKey).(uuid.UUID)
	state, err := s.Game.PlayerState(id)
	if err != nil {
		return gameError(err, c)
	}
	return c.JSON(state)
}
