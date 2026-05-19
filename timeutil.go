package main

import (
	"fmt"
	"strconv"
	"strings"
)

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
