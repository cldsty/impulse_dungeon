package main

import (
	"fmt"
	"sort"
)

// printFinalReport writes one final summary line per player.
func (e *Engine) printFinalReport() {
	if e.err != nil {
		return
	}
	if _, e.err = fmt.Fprintln(e.out, "Final report:"); e.err != nil {
		return
	}

	sort.Ints(e.playerID)
	for _, id := range e.playerID {
		if e.err != nil {
			return
		}

		player := e.players[id]
		total := 0
		if player.HasEntered && player.EndedAt >= player.EnteredAt {
			total = player.EndedAt - player.EnteredAt
		}

		_, e.err = fmt.Fprintf(
			e.out,
			"[%s] %d [%s, %s, %s] HP:%d\n",
			e.finalStatus(player),
			player.ID,
			formatDuration(total),
			formatDuration(e.averageFloorTime(player)),
			formatDuration(player.BossTime),
			player.Health,
		)
	}
}

// finalStatus converts the internal player status into the report status string.
func (e *Engine) finalStatus(player *Player) string {
	switch player.Status {
	case statusSuccess:
		return "SUCCESS"
	case statusDisqual, statusUnknown:
		return "DISQUAL"
	default:
		return "FAIL"
	}
}

// averageFloorTime calculates the average clear time across completed monster floors.
func (e *Engine) averageFloorTime(player *Player) int {
	if player.FloorTimes == nil {
		return 0
	}

	cleared := 0
	total := 0
	// The boss floor is not included in the average monster-floor clear time.
	for floor := 1; floor < e.cfg.Floors; floor++ {
		if player.FloorCleared[floor] {
			cleared++
			total += player.FloorTimes[floor]
		}
	}
	if cleared == 0 {
		return 0
	}

	return total / cleared
}
