package api

import "github.com/gofiber/fiber/v3"

func (s *SebQuizServer) GetResponseState(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(s.Game.ResponseState())
}
