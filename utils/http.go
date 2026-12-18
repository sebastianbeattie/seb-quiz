package utils

import "github.com/gofiber/fiber/v3"

func NotFoundError(detail string, c fiber.Ctx) error {
	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "NotFoundError", "detail": detail})
}

func InternalServerError(detail error, c fiber.Ctx) error {
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "InternalServerError", "detail": detail.Error()})
}

func BadRequest(detail error, c fiber.Ctx) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "BadRequest", "detail": detail.Error()})
}

func Unauthorised(detail string, c fiber.Ctx) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "UnauthorisedError", "detail": detail})
}
