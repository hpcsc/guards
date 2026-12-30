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

type Convention struct {
	Kind      string `yaml:"kind"`
	Name      string `yaml:"name"`
	Pattern   string `yaml:"pattern"`
	Scope     string `yaml:"scope"`
	Guideline string `yaml:"guideline"`
}

type Settings struct {
	Layers      Layers
	Conventions []Convention
	Checks      []string
	Scripts     []string
}

func Parse(data []byte) (Settings, error) {
	var doc struct {
		Layers      *Layers      `yaml:"layers"`
		Conventions []Convention `yaml:"conventions"`
		Checks      []string     `yaml:"checks"`
		Scripts     []string     `yaml:"scripts"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Settings{}, err
	}
	if doc.Layers == nil {
		return Settings{}, errors.New("missing layers key in config")
	}

	return Settings{Layers: *doc.Layers, Conventions: doc.Conventions, Checks: doc.Checks, Scripts: doc.Scripts}, nil
}

func (c Settings) Validate() error {
	if err := c.Layers.Validate(); err != nil {
		return err
	}
	for i, convention := range c.Conventions {
		if err := convention.Validate(); err != nil {
			return fmt.Errorf("convention %d: %w", i, err)
		}
	}
	for i, check := range c.Checks {
		if check == "" {
			return fmt.Errorf("check %d: missing name", i)
		}
	}
	for i, script := range c.Scripts {
		if script == "" {
			return fmt.Errorf("script %d: missing path", i)
		}
	}
	return nil
}

func (c Convention) Validate() error {
	if c.Name == "" {
		return errors.New("missing name")
	}
	if c.Pattern == "" {
		return fmt.Errorf("%q: missing pattern", c.Name)
	}
	if c.Guideline == "" {
		return fmt.Errorf("%q: missing guideline", c.Name)
	}
	switch c.Kind {
	case "forbid-name":
		return nil
	case "require-pattern":
		if c.Scope == "" {
			return fmt.Errorf("%q: missing scope", c.Name)
		}
		return nil
	case "":
		return fmt.Errorf("%q: missing kind", c.Name)
	default:
		return fmt.Errorf("%q: unknown kind %q", c.Name, c.Kind)
	}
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
