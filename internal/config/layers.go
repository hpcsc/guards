package config

import (
	"errors"

	"go.yaml.in/yaml/v3"
)

type Layers struct {
	Order []string            `yaml:"order"`
	Map   map[string][]string `yaml:"map"`
}

func Parse(data []byte) (Layers, error) {
	var doc struct {
		Layers *Layers `yaml:"layers"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Layers{}, err
	}
	if doc.Layers == nil {
		return Layers{}, errors.New("missing layers key in config")
	}

	return *doc.Layers, nil
}
