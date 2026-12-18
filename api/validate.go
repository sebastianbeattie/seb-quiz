package api

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

func parseAndValidate[T any](c fiber.Ctx) (*T, error) {
	body := new(T)
	if err := c.Bind().Body(body); err != nil {
		return nil, err
	}
	if err := validate.Struct(body); err != nil {
		return nil, err
	}
	return body, nil
}
