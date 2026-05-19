package main

// handleRegister registers a previously unknown player.
func (e *Engine) handleRegister(event Event, player *Player) {
	if player.Status != statusUnknown {
		e.impossible(event, player)
		return
	}

	player.Status = statusRegistered
	e.output(event.Time, "Player [%d] registered", player.ID)
}

// handleEnterDungeon starts the player's challenge inside the dungeon.
func (e *Engine) handleEnterDungeon(event Event, player *Player) {
	// Entry is allowed only during the open interval: OpenAt <= event time < CloseAt.
	if player.Status != statusRegistered || event.Time < e.openAt || event.Time >= e.closeAt {
		e.impossible(event, player)
		return
	}

	player.Status = statusActive
	player.HasEntered = true
	player.EnteredAt = event.Time
	player.Floor = 1
	player.MonsterKills = make([]int, e.cfg.Floors)
	player.FloorCleared = make([]bool, e.cfg.Floors)
	player.FloorTimes = make([]int, e.cfg.Floors)

	e.enterFloor(player, event.Time)
	e.output(event.Time, "Player [%d] entered the dungeon", player.ID)
}

// handleKillMonster records a monster kill and marks the floor complete when the last monster dies.
func (e *Engine) handleKillMonster(event Event, player *Player) {
	if !e.canKillMonster(player) {
		e.impossible(event, player)
		return
	}

	player.MonsterKills[player.Floor]++
	e.output(event.Time, "Player [%d] killed the monster", player.ID)

	if player.MonsterKills[player.Floor] == e.cfg.Monsters {
		// Floor clear time stops at the last monster kill. Waiting on an already cleared floor is ignored.
		player.FloorTimes[player.Floor] += event.Time - player.FloorEnterTime
		player.FloorCleared[player.Floor] = true
	}
}

// handleNextFloor moves the player to the next floor after the current one is cleared.
func (e *Engine) handleNextFloor(event Event, player *Player) {
	if !e.canMoveNext(player) {
		e.impossible(event, player)
		return
	}

	e.leaveCurrentFloor(player, event.Time)
	player.Floor++
	e.enterFloor(player, event.Time)
	e.output(event.Time, "Player [%d] went to the next floor", player.ID)
}

// handlePreviousFloor moves the player back one floor when such movement is valid.
func (e *Engine) handlePreviousFloor(event Event, player *Player) {
	if player.Status != statusActive || player.Floor <= 1 {
		e.impossible(event, player)
		return
	}

	e.leaveCurrentFloor(player, event.Time)
	player.Floor--
	e.enterFloor(player, event.Time)
	e.output(event.Time, "Player [%d] went to the previous floor", player.ID)
}

// handleEnterBossFloor starts boss-floor timing after all monster floors are complete.
func (e *Engine) handleEnterBossFloor(event Event, player *Player) {
	// The boss floor is the last floor and is available only after all monster floors are cleared.
	if !e.canEnterBossFloor(player) {
		e.impossible(event, player)
		return
	}

	player.BossEntered = true
	player.BossEnterTime = event.Time
	e.output(event.Time, "Player [%d] entered the boss's floor", player.ID)
}

// handleKillBoss records the boss kill and the elapsed boss-fight time.
func (e *Engine) handleKillBoss(event Event, player *Player) {
	if player.Status != statusActive || player.Floor != e.cfg.Floors || !player.BossEntered || player.BossKilled {
		e.impossible(event, player)
		return
	}

	player.BossTime += event.Time - player.BossEnterTime
	player.BossKilled = true
	e.output(event.Time, "Player [%d] killed the boss", player.ID)
}

// handleLeaveDungeon ends the active challenge as SUCCESS or FAIL.
func (e *Engine) handleLeaveDungeon(event Event, player *Player) {
	if player.Status != statusActive {
		e.impossible(event, player)
		return
	}

	e.endActivePlayer(player, event.Time)
	e.output(event.Time, "Player [%d] left the dungeon", player.ID)
}

// handleCannotContinue disqualifies a registered or active player with the provided reason.
func (e *Engine) handleCannotContinue(event Event, player *Player) {
	if player.Status != statusRegistered && player.Status != statusActive {
		e.impossible(event, player)
		return
	}

	e.endDisqualified(player, event.Time)

	reason := event.Extra
	if reason == "" {
		reason = "unknown"
	}

	e.output(event.Time, "Player [%d] cannot continue due to [%s]", player.ID, reason)
}

// handleRestoreHealth restores health while respecting the maximum HP rule.
func (e *Engine) handleRestoreHealth(event Event, player *Player) {
	health, ok := parsePositiveExtra(event.Extra)
	if player.Status != statusActive || !ok {
		e.impossible(event, player)
		return
	}

	player.Health += health
	if player.Health > maxHealth {
		player.Health = maxHealth
	}

	e.output(event.Time, "Player [%d] has restored [%d] of health", player.ID, health)
}

// handleDamage applies damage and ends the challenge if the player dies.
func (e *Engine) handleDamage(event Event, player *Player) {
	damage, ok := parsePositiveExtra(event.Extra)
	if player.Status != statusActive || !ok {
		e.impossible(event, player)
		return
	}

	player.Health -= damage
	e.output(event.Time, "Player [%d] recieved [%d] of damage", player.ID, damage)

	if player.Health <= 0 {
		player.Health = 0
		e.endFailed(player, event.Time)
		e.output(event.Time, "Player [%d] is dead", player.ID)
	}
}
