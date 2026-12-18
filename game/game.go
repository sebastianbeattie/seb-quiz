package game

import (
	"time"

	"github.com/ElementalMP4/loggerino/log"
	"github.com/google/uuid"
)

const PlayerExpiryDuration time.Duration = 5 * time.Minute
const HouseKeepingInterval time.Duration = 1 * time.Minute

func New(quiz *Quiz) *Game {
	g := Game{
		KnownPlayers: map[uuid.UUID]*Player{},
		State: GameState{
			QuizName:      quiz.Name,
			Questions:     quiz.Questions,
			QuestionIndex: 0,
			Status:        Waiting,
			Responses:     make(map[int]map[uuid.UUID]bool),
		},
	}
	go g.runHouseKeeper()
	return &g
}

func (g *Game) runHouseKeeper() {
	ticker := time.NewTicker(HouseKeepingInterval)
	defer ticker.Stop()

	for range ticker.C {
		g.DoHouseKeeping()
	}
}

func (g *Game) NewPlayer() *Player {
	g.mu.Lock()
	defer g.mu.Unlock()

	id := uuid.New()
	p := Player{
		ID:            id,
		LastHeartBeat: time.Now(),
	}
	g.KnownPlayers[id] = &p
	return &p
}

func (g *Game) HasPlayer(id uuid.UUID) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.hasActivePlayerLocked(id)
}

func (g *Game) hasActivePlayerLocked(id uuid.UUID) bool {
	player, ok := g.KnownPlayers[id]
	return ok && player.LastHeartBeat.Add(PlayerExpiryDuration).After(time.Now())
}

func (g *Game) DoHouseKeeping() {
	g.mu.Lock()
	defer g.mu.Unlock()

	playersToKeep := map[uuid.UUID]*Player{}
	for _, player := range g.KnownPlayers {
		if player.LastHeartBeat.Add(PlayerExpiryDuration).After(time.Now()) {
			playersToKeep[player.ID] = player
		} else {
			log.Infof("housekeeper", "Discarded player %s", player.ID.String())
		}
	}

	g.KnownPlayers = playersToKeep
}
