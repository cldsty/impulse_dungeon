package main

import "testing"

// TestParseClock verifies accepted and rejected HH:MM:SS inputs.
func TestParseClock(t *testing.T) {
	t.Parallel()

	// The current parser accepts hour values above 23 because the task does not define an upper bound.
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "midnight", input: "00:00:00", want: 0},
		{name: "normal", input: "14:05:09", want: 14*60*60 + 5*60 + 9},
		{name: "duration beyond day is accepted", input: "25:00:00", want: 25 * 60 * 60},
		{name: "missing leading zero", input: "1:00:00", wantErr: true},
		{name: "bad minute", input: "10:60:00", wantErr: true},
		{name: "bad second", input: "10:00:60", wantErr: true},
		{name: "bad text", input: "aa:00:00", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseClock(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseClock(%q) expected error", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseClock(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("parseClock(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

// TestFormatDuration verifies output formatting and negative-value clamping.
func TestFormatDuration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		seconds int
		want    string
	}{
		{seconds: 0, want: "00:00:00"},
		{seconds: 5, want: "00:00:05"},
		{seconds: 65, want: "00:01:05"},
		{seconds: 3661, want: "01:01:01"},
		{seconds: -10, want: "00:00:00"},
	}

	for _, tt := range tests {
		got := formatDuration(tt.seconds)
		if got != tt.want {
			t.Fatalf("formatDuration(%d) = %q, want %q", tt.seconds, got, tt.want)
		}
	}
}

// TestParsePositiveExtra verifies validation for health and damage parameters.
func TestParsePositiveExtra(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  int
		ok    bool
	}{
		{input: "10", want: 10, ok: true},
		{input: " 25 ", want: 25, ok: true},
		{input: "0", ok: false},
		{input: "-1", ok: false},
		{input: "many words", ok: false},
	}

	for _, tt := range tests {
		got, ok := parsePositiveExtra(tt.input)
		if ok != tt.ok {
			t.Fatalf("parsePositiveExtra(%q) ok = %t, want %t", tt.input, ok, tt.ok)
		}
		if ok && got != tt.want {
			t.Fatalf("parsePositiveExtra(%q) value = %d, want %d", tt.input, got, tt.want)
		}
	}
}
