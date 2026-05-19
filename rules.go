package main

// canKillMonster reports whether the player may kill a monster on the current floor.
func (e *Engine) canKillMonster(player *Player) bool {
	// Monsters exist only on normal floors. The last floor is reserved for the boss.
	if player.Status != statusActive || player.Floor <= 0 || player.Floor >= e.cfg.Floors {
		return false
	}
	if e.cfg.Monsters == 0 || player.FloorCleared[player.Floor] {
		return false
	}

	return player.MonsterKills[player.Floor] < e.cfg.Monsters
}

// canMoveNext reports whether the player may move to the next floor.
func (e *Engine) canMoveNext(player *Player) bool {
	if player.Status != statusActive || player.Floor <= 0 || player.Floor >= e.cfg.Floors {
		return false
	}

	return player.FloorCleared[player.Floor]
}

// canEnterBossFloor reports whether the player may receive the boss-floor entry event.
func (e *Engine) canEnterBossFloor(player *Player) bool {
	if player.Status != statusActive || player.Floor != e.cfg.Floors || player.BossKilled || player.BossEntered {
		return false
	}

	return e.allMonsterFloorsCleared(player)
}

// allMonsterFloorsCleared checks completion of every non-boss floor.
func (e *Engine) allMonsterFloorsCleared(player *Player) bool {
	// Floors are 1-based. e.cfg.Floors itself is the boss floor, so it is excluded here.
	for floor := 1; floor < e.cfg.Floors; floor++ {
		if !player.FloorCleared[floor] {
			return false
		}
	}

	return true
}

// enterFloor stores the floor entry timestamp and handles empty monster floors.
func (e *Engine) enterFloor(player *Player, at int) {
	player.FloorEnterTime = at
	if player.Floor > 0 && player.Floor < e.cfg.Floors && e.cfg.Monsters == 0 {
		player.FloorCleared[player.Floor] = true
	}
}

// leaveCurrentFloor closes any active floor or boss timing interval.
func (e *Engine) leaveCurrentFloor(player *Player, at int) {
	if player.Floor <= 0 {
		return
	}
	// Extra time on an already cleared floor is intentionally ignored by the average clear-time metric.
	if player.Floor < e.cfg.Floors && !player.FloorCleared[player.Floor] {
		player.FloorTimes[player.Floor] += at - player.FloorEnterTime
	}
	if player.Floor == e.cfg.Floors && player.BossEntered && !player.BossKilled {
		player.BossTime += at - player.BossEnterTime
		player.BossEntered = false
	}
}

// endActivePlayer finishes an active player and chooses SUCCESS or FAIL.
func (e *Engine) endActivePlayer(player *Player, at int) {
	e.leaveCurrentFloor(player, at)
	if e.isComplete(player) {
		player.Status = statusSuccess
	} else {
		player.Status = statusFail
	}

	player.EndedAt = at
}

// endFailed finishes the player with a FAIL result.
func (e *Engine) endFailed(player *Player, at int) {
	if player.Status == statusActive {
		e.leaveCurrentFloor(player, at)
	}

	player.Status = statusFail
	player.EndedAt = at
}

// endDisqualified finishes the player with a DISQUAL result.
func (e *Engine) endDisqualified(player *Player, at int) {
	if player.Status == statusActive {
		e.leaveCurrentFloor(player, at)
	}

	player.Status = statusDisqual
	player.EndedAt = at
}

// isComplete checks the task's success condition for the dungeon.
func (e *Engine) isComplete(player *Player) bool {
	return e.allMonsterFloorsCleared(player) && player.BossKilled
}

// closeExpiredChallenges ends active challenges when the dungeon closing time has been reached.
func (e *Engine) closeExpiredChallenges(now int) {
	if now < e.closeAt {
		return
	}

	for _, player := range e.players {
		if player.Status == statusActive {
			e.endActivePlayer(player, e.closeAt)
		}
	}
}
