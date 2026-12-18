package api

import (
	"sebtitle/utils"

	"github.com/gofiber/fiber/v3"
)

type LoginRequest struct {
	Code string `json:"code" validate:"required,numeric,len=6"`
}

func (s *SebQuizServer) Login(c fiber.Ctx) error {
	req, err := parseAndValidate[LoginRequest](c)
	if err != nil {
		return utils.BadRequest(err, c)
	}

	if !s.Auth.ValidateCode(req.Code) {
		return utils.Unauthorised("invalid code", c)
	}

	token, expires, err := s.Auth.IssueToken()
	if err != nil {
		return utils.InternalServerError(err, c)
	}
	return c.JSON(fiber.Map{"token": token, "expires_at": expires})
}
