//go:build unit

package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hpcsc/guards/internal/guard"
	"github.com/stretchr/testify/require"
)

func runList(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	var stdout, stderr strings.Builder
	cmd := newCommand()
	cmd.Writer = &stdout
	cmd.ErrWriter = &stderr
	err := cmd.Run(context.Background(), append([]string{"guards", "list"}, args...))
	return stdout.String(), err
}

func tableRows(output string) [][]string {
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			rows = append(rows, fields)
		}
	}
	return rows
}

func builtInRows(enabled map[string]bool) [][]string {
	rows := [][]string{{"KIND", "ENGINE", "STATUS"}}
	for _, kind := range guard.BuiltInKinds() {
		status := "inactive"
		if enabled[kind.Name] {
			status = "enabled"
		}
		rows = append(rows, []string{kind.Name, kind.Engine, status})
	}
	return rows
}

func inactiveBuiltInRows() [][]string {
	return builtInRows(nil)
}

func writeListConfig(t *testing.T, dir, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".guards.yml"), []byte(content), 0o600))
}

func TestBuiltInKindsAgreement(t *testing.T) {
	t.Run("built-in adapter kinds are exactly the model guards registered in guardsByName", func(t *testing.T) {
		names := make(map[string]bool)
		for _, kind := range guard.BuiltInKinds() {
			if kind.Engine != "adapter" {
				continue
			}
			require.Contains(t, guardsByName, kind.Name)
			names[kind.Name] = true
		}
		require.Len(t, names, len(guardsByName))
		for name := range guardsByName {
			require.True(t, names[name], "guard %q missing from built-in kinds", name)
		}
	})
}

func TestListCommand(t *testing.T) {
	t.Run("missing config", func(t *testing.T) {
		t.Run("lists every built-in kind as inactive with its engine", func(t *testing.T) {
			out, err := runList(t, t.TempDir())
			require.NoError(t, err)
			require.Equal(t, inactiveBuiltInRows(), tableRows(out))
		})

		t.Run("succeeds outside a git repository with no arguments or range flags", func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", "")

			out, err := runList(t, dir)
			require.NoError(t, err)
			require.Equal(t, inactiveBuiltInRows(), tableRows(out))
		})
	})

	t.Run("invalid config", func(t *testing.T) {
		t.Run("malformed YAML returns a parse error", func(t *testing.T) {
			dir := t.TempDir()
			writeListConfig(t, dir, "layers: [unclosed\n")

			_, err := runList(t, dir)
			require.ErrorContains(t, err, "yaml:")
		})

		t.Run("invalid layers returns a validation error", func(t *testing.T) {
			dir := t.TempDir()
			writeListConfig(t, dir, "layers:\n  order: [domain]\n  map:\n    other: [\"internal/other/\"]\n")

			_, err := runList(t, dir)
			require.ErrorContains(t, err, "other")
		})
	})

	t.Run("enabled state", func(t *testing.T) {
		t.Run("checks enable file-named-for-type and no-import-up is enabled by default", func(t *testing.T) {
			dir := t.TempDir()
			writeListConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
checks:
  - file-named-for-type
`)

			out, err := runList(t, dir)
			require.NoError(t, err)
			require.Equal(t, builtInRows(map[string]bool{
				"no-import-up":        true,
				"file-named-for-type": true,
			}), tableRows(out))
		})

		t.Run("a config without checks leaves file-named-for-type inactive", func(t *testing.T) {
			dir := t.TempDir()
			writeListConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
`)

			out, err := runList(t, dir)
			require.NoError(t, err)
			require.Equal(t, builtInRows(map[string]bool{
				"no-import-up": true,
			}), tableRows(out))
		})

		t.Run("a forbid-name convention enables only forbid-name among convention kinds", func(t *testing.T) {
			dir := t.TempDir()
			writeListConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
conventions:
  - kind: forbid-name
    name: no-should
    pattern: "^(should|may|might)"
    guideline: naming.md §4
`)

			out, err := runList(t, dir)
			require.NoError(t, err)
			require.Equal(t, builtInRows(map[string]bool{
				"no-import-up": true,
				"forbid-name":  true,
			}), tableRows(out))
		})

		t.Run("multiple checks and conventions each enable their kind", func(t *testing.T) {
			dir := t.TempDir()
			writeListConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
checks:
  - no-import-up
  - file-named-for-type
conventions:
  - kind: forbid-name
    name: no-should
    pattern: "^(should|may|might)"
    guideline: naming.md §4
  - kind: require-pattern
    name: unit-build-tag
    pattern: "//go:build unit"
    scope: "*_test.go"
    guideline: go/testing-patterns.md
`)

			out, err := runList(t, dir)
			require.NoError(t, err)
			require.Equal(t, builtInRows(map[string]bool{
				"no-import-up":        true,
				"file-named-for-type": true,
				"forbid-name":         true,
				"require-pattern":     true,
			}), tableRows(out))
		})

		t.Run("enabled and inactive kinds are distinguishable without running checks or git", func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", "")
			writeListConfig(t, dir, `layers:
  order: [domain]
  map:
    domain: ["internal/domain/"]
checks:
  - file-named-for-type
conventions:
  - kind: require-pattern
    name: unit-build-tag
    pattern: "//go:build unit"
    scope: "*_test.go"
    guideline: go/testing-patterns.md
`)

			out, err := runList(t, dir)
			require.NoError(t, err)
			require.Equal(t, builtInRows(map[string]bool{
				"no-import-up":        true,
				"file-named-for-type": true,
				"require-pattern":     true,
			}), tableRows(out))
		})
	})
}
