package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

const (
	eventRegister       = 1
	eventEnterDungeon   = 2
	eventKillMonster    = 3
	eventNextFloor      = 4
	eventPreviousFloor  = 5
	eventEnterBossFloor = 6
	eventKillBoss       = 7
	eventLeaveDungeon   = 8
	eventCannotContinue = 9
	eventRestoreHealth  = 10
	eventDamage         = 11

	maxHealth = 100
)

type Config struct {
	Floors   int
	Monsters int
	OpenAt   string
	Duration int
}

type Event struct {
	Time  int
	ID    int
	Type  int
	Extra string
}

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

type Engine struct {
	cfg      Config
	openAt   int
	closeAt  int
	players  map[int]*Player
	playerID []int
	out      io.Writer
	err      error
}

// main loads input files, creates the engine, and runs the event processing flow.
func main() {
	configPath := "config.json"
	eventsPath := "events"

	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	if len(os.Args) > 2 {
		eventsPath = os.Args[2]
	}
	if len(os.Args) > 3 {
		exitErr(errors.New("usage: go run . [config.json] [events]"))
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		exitErr(err)
	}

	events, err := loadEvents(eventsPath)
	if err != nil {
		exitErr(err)
	}

	engine, err := NewEngine(cfg, os.Stdout)
	if err != nil {
		exitErr(err)
	}

	if err := engine.Run(events); err != nil {
		exitErr(err)
	}
}

// exitErr prints a fatal error and terminates the program with a non-zero exit code.
func exitErr(err error) {
	_, _ = fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

// loadConfig reads and decodes the JSON dungeon configuration.
func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	return cfg, nil
}

// loadEvents reads event lines from disk and validates that timestamps never go backwards.
func loadEvents(path string) ([]Event, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}

	var events []Event
	scanner := bufio.NewScanner(file)
	lineNo := 0
	prevTime := -1

	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		event, err := parseEvent(line)
		if err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}

		if prevTime > event.Time {
			_ = file.Close()
			return nil, fmt.Errorf("line %d: event time is earlier than previous event", lineNo)
		}

		prevTime = event.Time
		events = append(events, event)
	}

	if err := scanner.Err(); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("scan events: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close events: %w", err)
	}

	return events, nil
}

// parseEvent converts one input line like "[14:00:00] 1 11 50" into an Event value.
func parseEvent(line string) (Event, error) {
	closeBracket := strings.IndexByte(line, ']')
	if !strings.HasPrefix(line, "[") || closeBracket != len("[HH:MM:SS]")-1 {
		return Event{}, fmt.Errorf("invalid time prefix %q", line)
	}

	seconds, err := parseClock(line[1:closeBracket])
	if err != nil {
		return Event{}, err
	}

	fields := strings.Fields(strings.TrimSpace(line[closeBracket+1:]))
	if len(fields) < 2 {
		return Event{}, errors.New("expected player id and event id")
	}

	id, err := strconv.Atoi(fields[0])
	if err != nil || id <= 0 {
		return Event{}, fmt.Errorf("invalid player id %q", fields[0])
	}

	eventType, err := strconv.Atoi(fields[1])
	if err != nil || eventType < eventRegister || eventType > eventDamage {
		return Event{}, fmt.Errorf("invalid event id %q", fields[1])
	}

	extra := ""
	if len(fields) > 2 {
		extra = strings.Join(fields[2:], " ")
	}

	return Event{Time: seconds, ID: id, Type: eventType, Extra: extra}, nil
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

// parsePositiveExtra parses health and damage parameters, accepting only positive integers.
func parsePositiveExtra(extra string) (int, bool) {
	value, err := strconv.Atoi(strings.TrimSpace(extra))
	return value, err == nil && value > 0
}

// parseClock converts an HH:MM:SS value into seconds for easier arithmetic.
func parseClock(value string) (int, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid time %q", value)
	}

	hour, err := parseTwoDigits(parts[0], "hour")
	if err != nil {
		return 0, err
	}

	minute, err := parseTwoDigits(parts[1], "minute")
	if err != nil {
		return 0, err
	}

	second, err := parseTwoDigits(parts[2], "second")
	if err != nil {
		return 0, err
	}

	if minute > 59 || second > 59 {
		return 0, fmt.Errorf("invalid time %q", value)
	}

	return hour*60*60 + minute*60 + second, nil
}

// parseTwoDigits validates and parses a two-digit time component.
func parseTwoDigits(value string, field string) (int, error) {
	if len(value) != 2 {
		return 0, fmt.Errorf("%s must contain two digits", field)
	}

	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, fmt.Errorf("%s must contain only digits", field)
		}
	}

	return strconv.Atoi(value)
}

// formatDuration converts seconds back to HH:MM:SS for output.
func formatDuration(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}

	hour := seconds / 3600
	seconds %= 3600
	minute := seconds / 60
	second := seconds % 60

	return fmt.Sprintf("%02d:%02d:%02d", hour, minute, second)
}
