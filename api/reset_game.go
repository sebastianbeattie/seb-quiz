package api

import "github.com/gofiber/fiber/v3"

func (s *SebQuizServer) ResetGame(c fiber.Ctx) error {
	s.Game.Reset()
	return c.SendStatus(fiber.StatusNoContent)
}
