package api

import (
	"sebtitle/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// AnswerRequest uses a zero-based index and a boolean yes/no answer.
// The player token is supplied in the Authorization Bearer header.
// Pointers distinguish omitted values from valid zero and false values.
type AnswerRequest struct {
	QuestionIndex *int  `json:"question_index" validate:"required,gte=0"`
	Answer        *bool `json:"answer" validate:"required"`
}

func (s *SebQuizServer) PostAnswer(c fiber.Ctx) error {
	req, err := parseAndValidate[AnswerRequest](c)
	if err != nil {
		return utils.BadRequest(err, c)
	}
	id := c.Locals(playerIDKey).(uuid.UUID)
	if err := s.Game.SubmitAnswer(id, *req.QuestionIndex, *req.Answer); err != nil {
		return gameError(err, c)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
