package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const configFile = ".guards.yml"

func Load(dir string) (Layers, error) {
	path := filepath.Join(dir, configFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return Layers{}, fmt.Errorf("read %s: %w", configFile, err)
	}

	layers, err := Parse(data)
	if err != nil {
		return Layers{}, fmt.Errorf("parse %s: %w", configFile, err)
	}
	if err := layers.Validate(); err != nil {
		return Layers{}, fmt.Errorf("validate %s: %w", configFile, err)
	}

	return layers, nil
}
