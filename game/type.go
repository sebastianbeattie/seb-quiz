package game

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Game struct {
	KnownPlayers map[uuid.UUID]*Player
	mu           sync.Mutex
	State        GameState
}

type Question struct {
	Question string `json:"question"`
	Type     string `json:"type"`
}

type Quiz struct {
	Name      string     `json:"quiz"`
	Questions []Question `json:"questions"`
}

type GameState struct {
	QuizName      string
	Questions     []Question
	QuestionIndex int
	Status        Status
	Responses     map[int]map[uuid.UUID]bool
}

type Status string

const (
	Waiting Status = "waiting"
	Started Status = "started"
	Ended   Status = "ended"
)

type PlayerState struct {
	QuizName       string                  `json:"quiz_name"`
	QuestionCount  int                     `json:"question_count"`
	Heartbeat      time.Time               `json:"heartbeat"`
	QuestionIndex  int                     `json:"question_index"`
	State          Status                  `json:"state"`
	Question       *Question               `json:"question,omitempty"`
	IsLastQuestion bool                    `json:"is_last_question"`
	HasAnswered    bool                    `json:"has_answered"`
	Answer         *bool                   `json:"answer"`
	Stats          *QuestionStats          `json:"stats,omitempty"`
	Questions      []PlayerQuestionResults `json:"questions,omitempty"`
}

type AdminState struct {
	QuizName      string            `json:"quiz_name"`
	State         Status            `json:"state"`
	QuestionIndex int               `json:"question_index"`
	ActivePlayers int               `json:"active_players"`
	Questions     []QuestionResults `json:"questions"`
}

type QuestionResults struct {
	Question
	QuestionStats
	QuestionIndex int                `json:"question_index"`
	Responses     map[uuid.UUID]bool `json:"responses"`
}

type QuestionStats struct {
	Yes int `json:"yes"`
	No  int `json:"no"`
}

type PlayerQuestionResults struct {
	Question
	QuestionStats
	QuestionIndex int   `json:"question_index"`
	Answer        *bool `json:"answer"`
}

type Player struct {
	ID            uuid.UUID
	LastHeartBeat time.Time
}
