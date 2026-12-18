package api

import "github.com/gofiber/fiber/v3"

func (s *SebQuizServer) NextQuestion(c fiber.Ctx) error {
	s.Game.NextQuestion()
	return c.SendStatus(fiber.StatusNoContent)
}
