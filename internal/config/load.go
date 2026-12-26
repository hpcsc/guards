package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const configFile = ".guards.yml"

func Load(dir string) (Settings, error) {
	path := filepath.Join(dir, configFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, fmt.Errorf("read %s: %w", configFile, err)
	}

	cfg, err := Parse(data)
	if err != nil {
		return Settings{}, fmt.Errorf("parse %s: %w", configFile, err)
	}
	if err := cfg.Validate(); err != nil {
		return Settings{}, fmt.Errorf("validate %s: %w", configFile, err)
	}

	return cfg, nil
}
