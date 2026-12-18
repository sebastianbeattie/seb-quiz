package game

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrPlayerNotFound     = errors.New("player does not exist or has expired")
	ErrGameNotStarted     = errors.New("game is not accepting answers")
	ErrNotCurrentQuestion = errors.New("answers must be for the current question")
	ErrAlreadyAnswered    = errors.New("player has already answered this question")
)

func (g *Game) Start() {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State.Status == Waiting {
		g.State.Status = Started
	}
}

func (g *Game) NextQuestion() {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State.Status != Started {
		return
	}
	if g.State.QuestionIndex < len(g.State.Questions)-1 {
		g.State.QuestionIndex++
	} else {
		g.State.Status = Ended
	}
}

func (g *Game) Reset() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.KnownPlayers = make(map[uuid.UUID]*Player)
	g.State.QuestionIndex = 0
	g.State.Status = Waiting
	g.State.Responses = make(map[int]map[uuid.UUID]bool)
}

func (g *Game) SubmitAnswer(id uuid.UUID, questionIndex int, answer bool) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if !g.hasActivePlayerLocked(id) {
		return ErrPlayerNotFound
	}
	if g.State.Status != Started {
		return ErrGameNotStarted
	}
	if questionIndex != g.State.QuestionIndex {
		return ErrNotCurrentQuestion
	}
	responses := g.State.Responses[questionIndex]
	if _, answered := responses[id]; answered {
		return ErrAlreadyAnswered
	}
	if responses == nil {
		responses = make(map[uuid.UUID]bool)
		g.State.Responses[questionIndex] = responses
	}
	responses[id] = answer
	return nil
}

// PlayerState refreshes an active player's heartbeat and returns a game snapshot atomically.
// Totals are revealed after answering; complete summaries are revealed when the game ends.
func (g *Game) PlayerState(id uuid.UUID) (PlayerState, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if !g.hasActivePlayerLocked(id) {
		return PlayerState{}, ErrPlayerNotFound
	}
	player := g.KnownPlayers[id]
	player.LastHeartBeat = time.Now()
	state := PlayerState{
		QuizName:       g.State.QuizName,
		QuestionCount:  len(g.State.Questions),
		Heartbeat:      player.LastHeartBeat,
		QuestionIndex:  g.State.QuestionIndex,
		State:          g.State.Status,
		IsLastQuestion: g.State.QuestionIndex == len(g.State.Questions)-1,
	}
	answer, answered := g.State.Responses[g.State.QuestionIndex][id]
	state.HasAnswered = answered
	if answered {
		state.Answer = &answer
		stats := g.questionStatsLocked(g.State.QuestionIndex)
		state.Stats = &stats
	}
	if g.State.Status == Started {
		question := g.State.Questions[g.State.QuestionIndex]
		state.Question = &question
	}
	if g.State.Status == Ended {
		state.Questions = make([]PlayerQuestionResults, len(g.State.Questions))
		for i, question := range g.State.Questions {
			result := PlayerQuestionResults{
				Question:      question,
				QuestionStats: g.questionStatsLocked(i),
				QuestionIndex: i,
			}
			if answer, answered := g.State.Responses[i][id]; answered {
				result.Answer = &answer
			}
			state.Questions[i] = result
		}
	}
	return state, nil
}

func (g *Game) questionStatsLocked(index int) QuestionStats {
	var stats QuestionStats
	for _, answer := range g.State.Responses[index] {
		if answer {
			stats.Yes++
		} else {
			stats.No++
		}
	}
	return stats
}

func (g *Game) ResponseState() AdminState {
	g.mu.Lock()
	defer g.mu.Unlock()

	state := AdminState{
		QuizName:      g.State.QuizName,
		State:         g.State.Status,
		QuestionIndex: g.State.QuestionIndex,
		Questions:     make([]QuestionResults, len(g.State.Questions)),
	}
	now := time.Now()
	for _, player := range g.KnownPlayers {
		if player.LastHeartBeat.Add(PlayerExpiryDuration).After(now) {
			state.ActivePlayers++
		}
	}
	for i, question := range g.State.Questions {
		result := QuestionResults{
			Question:      question,
			QuestionStats: g.questionStatsLocked(i),
			QuestionIndex: i,
			Responses:     make(map[uuid.UUID]bool),
		}
		for id, answer := range g.State.Responses[i] {
			result.Responses[id] = answer
		}
		state.Questions[i] = result
	}
	return state
}
