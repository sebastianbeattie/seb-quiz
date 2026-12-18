package api

import (
	"errors"
	"sebtitle/game"
	"sebtitle/utils"

	"github.com/gofiber/fiber/v3"
)

func gameError(err error, c fiber.Ctx) error {
	switch {
	case errors.Is(err, game.ErrPlayerNotFound):
		return utils.NotFoundError(err.Error(), c)
	case errors.Is(err, game.ErrGameNotStarted),
		errors.Is(err, game.ErrNotCurrentQuestion),
		errors.Is(err, game.ErrAlreadyAnswered):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "ConflictError", "detail": err.Error(),
		})
	default:
		return utils.InternalServerError(err, c)
	}
}
