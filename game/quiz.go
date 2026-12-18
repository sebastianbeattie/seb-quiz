package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func LoadQuiz(path string) (*Quiz, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading quiz file: %w", err)
	}

	var q Quiz
	if err := json.Unmarshal(data, &q); err != nil {
		return nil, fmt.Errorf("parsing quiz file: %w", err)
	}
	if len(q.Questions) == 0 {
		return nil, errors.New("quiz file contains no questions")
	}
	for i, question := range q.Questions {
		if question.Question == "" || question.Type == "" {
			return nil, fmt.Errorf("question %d is missing a question or type", i+1)
		}
		if question.Type != "yesno" {
			return nil, fmt.Errorf("question %d has unsupported type %q", i+1, question.Type)
		}
	}
	return &q, nil
}
