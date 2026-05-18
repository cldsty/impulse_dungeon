package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestEngineReadmeExample verifies the full documented scenario from the task statement.
func TestEngineReadmeExample(t *testing.T) {
	t.Parallel()

	// the full README event stream must produce exactly the documented output.
	cfg := Config{Floors: 2, Monsters: 2, OpenAt: "14:05:00", Duration: 2}
	input := []string{
		"[14:00:00] 1 1",
		"[14:00:00] 2 1",
		"[14:10:00] 2 2",
		"[14:10:00] 3 2",
		"[14:11:00] 2 5",
		"[14:12:00] 3 3",
		"[14:14:00] 2 3",
		"[14:27:00] 2 11 60",
		"[14:29:00] 2 11 50",
		"[14:40:00] 1 2",
		"[14:41:00] 1 3",
		"[14:44:00] 1 11 50",
		"[14:45:00] 1 3",
		"[14:48:00] 1 4",
		"[14:48:00] 1 6",
		"[14:49:00] 1 11 25",
		"[14:49:02] 1 10 80",
		"[14:50:00] 1 11 65",
		"[14:59:00] 1 7",
		"[15:04:00] 1 8",
	}
	want := strings.Join([]string{
		"[14:00:00] Player [1] registered",
		"[14:00:00] Player [2] registered",
		"[14:10:00] Player [2] entered the dungeon",
		"[14:10:00] Player [3] is disqualified",
		"[14:11:00] Player [2] makes imposible move [5]",
		"[14:14:00] Player [2] killed the monster",
		"[14:27:00] Player [2] recieved [60] of damage",
		"[14:29:00] Player [2] recieved [50] of damage",
		"[14:29:00] Player [2] is dead",
		"[14:40:00] Player [1] entered the dungeon",
		"[14:41:00] Player [1] killed the monster",
		"[14:44:00] Player [1] recieved [50] of damage",
		"[14:45:00] Player [1] killed the monster",
		"[14:48:00] Player [1] went to the next floor",
		"[14:48:00] Player [1] entered the boss's floor",
		"[14:49:00] Player [1] recieved [25] of damage",
		"[14:49:02] Player [1] has restored [80] of health",
		"[14:50:00] Player [1] recieved [65] of damage",
		"[14:59:00] Player [1] killed the boss",
		"[15:04:00] Player [1] left the dungeon",
		"Final report:",
		"[SUCCESS] 1 [00:24:00, 00:05:00, 00:11:00] HP:35",
		"[FAIL] 2 [00:19:00, 00:00:00, 00:00:00] HP:0",
		"[DISQUAL] 3 [00:00:00, 00:00:00, 00:00:00] HP:100",
		"",
	}, "\n")

	got := runEngine(t, cfg, input)
	if got != want {
		t.Fatalf("output mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// TestEngineImportantEdgeCases checks important boundary and failure scenarios.
func TestEngineImportantEdgeCases(t *testing.T) {
	t.Parallel()

	// These scenarios check closing time, zero monsters, midnight entry, health cap,
	// disqualification, and multi-word reasons.
	tests := []struct {
		name   string
		cfg    Config
		input  []string
		assert func(t *testing.T, output string)
	}{
		{
			name: "dungeon closes before event at exact close time",
			cfg:  Config{Floors: 2, Monsters: 1, OpenAt: "10:00:00", Duration: 1},
			input: []string{
				"[10:00:00] 1 1",
				"[10:00:00] 1 2",
				"[10:10:00] 1 3",
				"[10:20:00] 1 4",
				"[10:20:00] 1 6",
				"[11:00:00] 1 7",
			},
			assert: func(t *testing.T, output string) {
				assertContains(t, output, "[FAIL] 1 [01:00:00, 00:10:00, 00:40:00] HP:100")
				assertNotContains(t, output, "killed the boss")
			},
		},
		{
			name: "zero monsters floor is cleared immediately",
			cfg:  Config{Floors: 2, Monsters: 0, OpenAt: "10:00:00", Duration: 1},
			input: []string{
				"[10:00:00] 1 1",
				"[10:00:00] 1 2",
				"[10:05:00] 1 4",
				"[10:05:00] 1 6",
				"[10:10:00] 1 7",
				"[10:11:00] 1 8",
			},
			assert: func(t *testing.T, output string) {
				assertContains(t, output, "[SUCCESS] 1 [00:11:00, 00:00:00, 00:05:00] HP:100")
			},
		},
		{
			name: "entry at midnight counts as entered",
			cfg:  Config{Floors: 2, Monsters: 1, OpenAt: "00:00:00", Duration: 1},
			input: []string{
				"[00:00:00] 1 1",
				"[00:00:00] 1 2",
				"[00:10:00] 1 8",
			},
			assert: func(t *testing.T, output string) {
				assertContains(t, output, "[FAIL] 1 [00:10:00, 00:00:00, 00:00:00] HP:100")
			},
		},
		{
			name: "health restore is capped at one hundred",
			cfg:  Config{Floors: 2, Monsters: 1, OpenAt: "10:00:00", Duration: 1},
			input: []string{
				"[10:00:00] 1 1",
				"[10:00:00] 1 2",
				"[10:01:00] 1 11 30",
				"[10:02:00] 1 10 100",
				"[10:03:00] 1 8",
			},
			assert: func(t *testing.T, output string) {
				assertContains(t, output, "[FAIL] 1 [00:03:00, 00:00:00, 00:00:00] HP:100")
			},
		},
		{
			name: "events after disqualification are ignored",
			cfg:  Config{Floors: 2, Monsters: 1, OpenAt: "10:00:00", Duration: 1},
			input: []string{
				"[10:00:00] 1 2",
				"[10:01:00] 1 1",
				"[10:02:00] 1 2",
			},
			assert: func(t *testing.T, output string) {
				assertContains(t, output, "[10:00:00] Player [1] is disqualified")
				assertContains(t, output, "[DISQUAL] 1 [00:00:00, 00:00:00, 00:00:00] HP:100")
				assertNotContains(t, output, "registered")
				assertNotContains(t, output, "entered the dungeon")
			},
		},
		{
			name: "cannot continue with multi word reason",
			cfg:  Config{Floors: 2, Monsters: 1, OpenAt: "10:00:00", Duration: 1},
			input: []string{
				"[10:00:00] 1 1",
				"[10:01:00] 1 9 out of arrows",
			},
			assert: func(t *testing.T, output string) {
				assertContains(t, output, "[10:01:00] Player [1] cannot continue due to [out of arrows]")
				assertContains(t, output, "[DISQUAL] 1 [00:00:00, 00:00:00, 00:00:00] HP:100")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			output := runEngine(t, tt.cfg, tt.input)
			tt.assert(t, output)
		})
	}
}

// runEngine converts textual event lines, runs the engine, and returns captured output.
func runEngine(t *testing.T, cfg Config, lines []string) string {
	t.Helper()

	events := make([]Event, 0, len(lines))
	for _, line := range lines {
		event, err := parseEvent(line)
		if err != nil {
			t.Fatalf("parseEvent(%q): %v", line, err)
		}
		events = append(events, event)
	}

	var out bytes.Buffer
	engine, err := NewEngine(cfg, &out)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	if err := engine.Run(events); err != nil {
		t.Fatalf("Run: %v", err)
	}

	return out.String()
}

// assertContains fails the test when the expected substring is missing.
func assertContains(t *testing.T, text string, substr string) {
	t.Helper()

	if !strings.Contains(text, substr) {
		t.Fatalf("expected output to contain %q\noutput:\n%s", substr, text)
	}
}

// assertNotContains fails the test when the forbidden substring is present.
func assertNotContains(t *testing.T, text string, substr string) {
	t.Helper()

	if strings.Contains(text, substr) {
		t.Fatalf("expected output not to contain %q\noutput:\n%s", substr, text)
	}
}
