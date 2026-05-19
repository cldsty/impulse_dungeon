package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Floors   int
	Monsters int
	OpenAt   string
	Duration int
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
