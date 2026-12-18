package api

import (
	"github.com/gofiber/fiber/v3"
)

func (s *SebQuizServer) GetGameToken(c fiber.Ctx) error {
	player := s.Game.NewPlayer()
	return c.JSON(fiber.Map{"token": player.ID.String()})
}
