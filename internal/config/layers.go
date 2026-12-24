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
		prefixes := l.Map[name]
		if len(prefixes) == 0 {
			return fmt.Errorf("layer %q in order has no entry in map", name)
		}
		for _, prefix := range prefixes {
			if !l.isFolderPrefix(prefix) {
				return fmt.Errorf("prefix %q of layer %q is not a folder prefix", prefix, name)
			}
		}
	}

	return nil
}

func (l Layers) isFolderPrefix(prefix string) bool {
	if !strings.HasSuffix(prefix, "/") {
		return false
	}
	for _, part := range strings.Split(strings.TrimSuffix(prefix, "/"), "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
		if _, err := path.Match(part, part); err != nil {
			return false
		}
	}
	return true
}

func (l Layers) LayerFor(relPath string) (string, bool) {
	parts := strings.Split(strings.Trim(relPath, "/"), "/")
	bestLayer := ""
	bestDepth := 0
	for _, name := range l.Order {
		for _, prefix := range l.Map[name] {
			prefixParts := strings.Split(strings.TrimSuffix(prefix, "/"), "/")
			if len(prefixParts) > bestDepth && l.matches(parts, prefixParts) {
				bestDepth = len(prefixParts)
				bestLayer = name
			}
		}
	}
	return bestLayer, bestDepth > 0
}

func (l Layers) matches(parts, prefixParts []string) bool {
	if len(prefixParts) > len(parts) {
		return false
	}
	for i, seg := range prefixParts {
		if ok, _ := path.Match(seg, parts[i]); !ok {
			return false
		}
	}
	return true
}
