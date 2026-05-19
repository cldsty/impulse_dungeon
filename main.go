package main

import (
	"errors"
	"fmt"
	"os"
)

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
