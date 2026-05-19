package main

const maxHealth = 100

type PlayerStatus int

const (
	statusUnknown PlayerStatus = iota
	statusRegistered
	statusActive
	statusSuccess
	statusFail
	statusDisqual
)

type Player struct {
	ID     int
	Status PlayerStatus
	Health int

	// HasEntered separates "the player never entered" from a valid entry at exactly 00:00:00.
	HasEntered bool
	EnteredAt  int
	EndedAt    int

	// Floor-related slices are indexed by floor number. Index 0 is deliberately unused.
	Floor          int
	FloorEnterTime int
	MonsterKills   []int
	FloorCleared   []bool
	FloorTimes     []int

	BossEntered   bool
	BossKilled    bool
	BossEnterTime int
	BossTime      int
}

// player returns an existing player or creates a new default player state.
func (e *Engine) player(id int) *Player {
	player, ok := e.players[id]
	if ok {
		return player
	}

	player = &Player{ID: id, Health: maxHealth}
	e.players[id] = player
	e.playerID = append(e.playerID, id)
	return player
}
