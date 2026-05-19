package main

import (
	"errors"
	"fmt"
	"io"
)

type Engine struct {
	cfg      Config
	openAt   int
	closeAt  int
	players  map[int]*Player
	playerID []int
	out      io.Writer
	err      error
}

// NewEngine validates the configuration and prepares an Engine instance.
func NewEngine(cfg Config, out io.Writer) (*Engine, error) {
	openAt, err := parseClock(cfg.OpenAt)
	if err != nil {
		return nil, fmt.Errorf("invalid OpenAt: %w", err)
	}
	if cfg.Floors < 1 {
		return nil, errors.New("floors must be positive")
	}
	if cfg.Monsters < 0 {
		return nil, errors.New("monsters cannot be negative")
	}
	if cfg.Duration <= 0 {
		return nil, errors.New("duration must be positive")
	}

	return &Engine{
		cfg:     cfg,
		openAt:  openAt,
		closeAt: openAt + cfg.Duration*60*60,
		players: make(map[int]*Player),
		out:     out,
	}, nil
}

// Run processes all events in order and prints the final report.
func (e *Engine) Run(events []Event) error {
	for _, event := range events {
		// CloseAt is exclusive. An event at the exact closing second is handled after the dungeon closes.
		e.closeExpiredChallenges(event.Time)

		if err := e.Handle(event); err != nil {
			return err
		}
		if e.err != nil {
			return e.err
		}
	}

	e.closeExpiredChallenges(e.closeAt)
	e.printFinalReport()
	return e.err
}

// Handle applies one event to the corresponding player state.
func (e *Engine) Handle(event Event) error {
	player := e.player(event.ID)
	// Once a player reaches a final state, later events for that player no longer affect the report.
	if player.Status == statusSuccess || player.Status == statusFail || player.Status == statusDisqual {
		return nil
	}

	// A player must register before any other event. Otherwise, the player is disqualified immediately.
	if event.Type != eventRegister && player.Status == statusUnknown {
		player.Status = statusDisqual
		player.EndedAt = event.Time
		e.output(event.Time, "Player [%d] is disqualified", player.ID)
		return nil
	}

	switch event.Type {
	case eventRegister:
		e.handleRegister(event, player)
	case eventEnterDungeon:
		e.handleEnterDungeon(event, player)
	case eventKillMonster:
		e.handleKillMonster(event, player)
	case eventNextFloor:
		e.handleNextFloor(event, player)
	case eventPreviousFloor:
		e.handlePreviousFloor(event, player)
	case eventEnterBossFloor:
		e.handleEnterBossFloor(event, player)
	case eventKillBoss:
		e.handleKillBoss(event, player)
	case eventLeaveDungeon:
		e.handleLeaveDungeon(event, player)
	case eventCannotContinue:
		e.handleCannotContinue(event, player)
	case eventRestoreHealth:
		e.handleRestoreHealth(event, player)
	case eventDamage:
		e.handleDamage(event, player)
	}

	return nil
}

// output prints one normalized event line and remembers the first write error.
func (e *Engine) output(seconds int, format string, args ...any) {
	if e.err != nil {
		return
	}

	// The original misspellings are kept intentionally because the output must match the task statement.
	_, e.err = fmt.Fprintf(e.out, "[%s] %s\n", formatDuration(seconds), fmt.Sprintf(format, args...))
}

// impossible prints the standard outgoing event for an invalid move.
func (e *Engine) impossible(event Event, player *Player) {
	e.output(event.Time, "Player [%d] makes imposible move [%d]", player.ID, event.Type)
}
