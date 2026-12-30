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

func inactiveBuiltInRows() [][]string {
	rows := [][]string{{"KIND", "ENGINE", "STATUS"}}
	for _, kind := range guard.BuiltInKinds() {
		rows = append(rows, []string{kind.Name, kind.Engine, "inactive"})
	}
	return rows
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
}
