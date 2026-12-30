//go:build unit

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/guards/internal/config"
	"github.com/stretchr/testify/require"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod found walking up from the working directory")
		}
		dir = parent
	}
}

func TestLoad(t *testing.T) {
	writeConfig := func(t *testing.T, dir, content string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".guards.yml"), []byte(content), 0o600))
	}

	t.Run("the repository's own .guards.yml parses and matches its declared layers", func(t *testing.T) {
		cfg, err := config.Load(repoRoot(t))
		require.NoError(t, err)
		require.Equal(t, []string{"cli", "core", "foundation"}, cfg.Layers.Order)
		require.Equal(t, map[string][]string{
			"cli":        {"cmd/", "internal/cli/"},
			"core":       {"internal/adapter/", "internal/core/", "internal/guard/"},
			"foundation": {"internal/config/", "internal/model/"},
		}, cfg.Layers.Map)
	})

	t.Run("a directory with a valid config returns its layers", func(t *testing.T) {
		dir := t.TempDir()
		writeConfig(t, dir, `layers:
  order: [domain, application]
  map:
    domain: ["internal/domain/"]
    application: ["internal/app/"]
`)

		cfg, err := config.Load(dir)
		require.NoError(t, err)
		require.Equal(t, []string{"domain", "application"}, cfg.Layers.Order)
		require.Equal(t, map[string][]string{
			"domain":      {"internal/domain/"},
			"application": {"internal/app/"},
		}, cfg.Layers.Map)
	})

	t.Run("a config that declares conventions loads them", func(t *testing.T) {
		dir := t.TempDir()
		writeConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
conventions:
  - kind: forbid-name
    name: no-should
    pattern: "^(should|may|might)"
    guideline: naming.md §4
`)

		cfg, err := config.Load(dir)
		require.NoError(t, err)
		require.Len(t, cfg.Conventions, 1)
		require.Equal(t, "no-should", cfg.Conventions[0].Name)
	})

	t.Run("a config that declares checks loads them", func(t *testing.T) {
		dir := t.TempDir()
		writeConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
checks:
  - file-named-for-type
`)

		cfg, err := config.Load(dir)
		require.NoError(t, err)
		require.Equal(t, []string{"file-named-for-type"}, cfg.Checks)
	})

	t.Run("a config that declares scripts loads them", func(t *testing.T) {
		dir := t.TempDir()
		writeConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
scripts:
  - .guards/scripts/check-own-conventions
  - scripts/check-layers
`)

		cfg, err := config.Load(dir)
		require.NoError(t, err)
		require.Equal(t, []string{
			".guards/scripts/check-own-conventions",
			"scripts/check-layers",
		}, cfg.Scripts)
	})

	t.Run("a directory with no config is an error naming the missing file", func(t *testing.T) {
		_, err := config.Load(t.TempDir())
		require.ErrorIs(t, err, os.ErrNotExist)
		require.ErrorContains(t, err, ".guards.yml")
	})

	t.Run("malformed YAML surfaces the parse error", func(t *testing.T) {
		dir := t.TempDir()
		writeConfig(t, dir, "layers: [unclosed\n")

		_, err := config.Load(dir)
		require.ErrorContains(t, err, "yaml:")
	})

	t.Run("an invalid layer declaration surfaces the validation error", func(t *testing.T) {
		dir := t.TempDir()
		writeConfig(t, dir, "layers:\n  order: [domain]\n  map:\n    other: [\"internal/other/\"]\n")

		_, err := config.Load(dir)
		require.ErrorContains(t, err, "other")
	})
}
