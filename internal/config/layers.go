package config

import (
	"errors"
	"fmt"
	"path"
	"strings"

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

func (l Layers) Validate() error {
	if len(l.Order) == 0 {
		return errors.New("empty layer order")
	}

	inOrder := make(map[string]bool, len(l.Order))
	for _, name := range l.Order {
		inOrder[name] = true
	}
	for name := range l.Map {
		if !inOrder[name] {
			return fmt.Errorf("layer %q in map is not in order", name)
		}
	}
	for _, name := range l.Order {
		globs := l.Map[name]
		if len(globs) == 0 {
			return fmt.Errorf("layer %q in order has no entry in map", name)
		}
		for _, glob := range globs {
			if !l.isFolderPrefix(glob) {
				return fmt.Errorf("glob %q of layer %q is not a folder prefix", glob, name)
			}
		}
	}

	return nil
}

func (l Layers) isFolderPrefix(glob string) bool {
	if !strings.HasSuffix(glob, "/") {
		return false
	}
	for _, part := range strings.Split(strings.TrimSuffix(glob, "/"), "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
		if _, err := path.Match(part, part); err != nil {
			return false
		}
	}
	return true
}
