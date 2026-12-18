package api

import "github.com/gofiber/fiber/v3"

func (s *SebQuizServer) StartGame(c fiber.Ctx) error {
	s.Game.Start()
	return c.SendStatus(fiber.StatusNoContent)
}
