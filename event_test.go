package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestParseEvent verifies parsing of a valid event with a multi-word ExtraParam.
func TestParseEvent(t *testing.T) {
	t.Parallel()

	// ExtraParam is intentionally multi-word here because event 9 reasons may contain spaces.
	event, err := parseEvent("[14:10:05] 9 9 cannot continue because of trap")
	if err != nil {
		t.Fatalf("parseEvent unexpected error: %v", err)
	}

	if event.Time != 14*60*60+10*60+5 {
		t.Fatalf("Time = %d", event.Time)
	}
	if event.ID != 9 {
		t.Fatalf("ID = %d", event.ID)
	}
	if event.Type != eventCannotContinue {
		t.Fatalf("Type = %d", event.Type)
	}
	if event.Extra != "cannot continue because of trap" {
		t.Fatalf("Extra = %q", event.Extra)
	}
}

// TestParseEventInvalid verifies that malformed event lines are rejected.
func TestParseEventInvalid(t *testing.T) {
	t.Parallel()

	tests := []string{
		"14:00:00] 1 1",
		"[14:00] 1 1",
		"[14:00:00] 0 1",
		"[14:00:00] 1 99",
		"[14:00:00] 1",
	}

	for _, input := range tests {
		if _, err := parseEvent(input); err == nil {
			t.Fatalf("parseEvent(%q) expected error", input)
		}
	}
}

// TestLoadEventsRejectsTimeGoingBackwards verifies chronological validation across lines.
func TestLoadEventsRejectsTimeGoingBackwards(t *testing.T) {
	t.Parallel()

	// The task allows equal timestamps, but events are not allowed to move backwards in time.
	path := filepath.Join(t.TempDir(), "events")
	content := strings.Join([]string{
		"[14:00:00] 1 1",
		"[13:59:59] 1 2",
	}, "\n")

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write events: %v", err)
	}

	if _, err := loadEvents(path); err == nil {
		t.Fatal("loadEvents expected error")
	}
}
