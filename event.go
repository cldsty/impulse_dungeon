package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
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
)

type Event struct {
	Time  int
	ID    int
	Type  int
	Extra string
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

// parsePositiveExtra parses health and damage parameters, accepting only positive integers.
func parsePositiveExtra(extra string) (int, bool) {
	value, err := strconv.Atoi(strings.TrimSpace(extra))
	return value, err == nil && value > 0
}
