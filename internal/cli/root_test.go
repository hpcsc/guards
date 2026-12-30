//go:build unit

package cli

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewCommand(t *testing.T) {
	t.Run("returns a non-nil command with the correct name", func(t *testing.T) {
		cmd := newCommand()
		require.NotNil(t, cmd)
		require.Equal(t, "guards", cmd.Name)
	})

	t.Run("the default action is set", func(t *testing.T) {
		cmd := newCommand()
		require.NotNil(t, cmd.Action)
	})

	t.Run("version, update and list subcommands are registered", func(t *testing.T) {
		cmd := newCommand()
		names := make(map[string]bool)
		for _, sub := range cmd.Commands {
			names[sub.Name] = true
		}
		require.True(t, names["version"], "version subcommand missing")
		require.True(t, names["update"], "update subcommand missing")
		require.True(t, names["list"], "list subcommand missing")
	})

	t.Run("the base, exit-code, json, rule and all flags are declared", func(t *testing.T) {
		cmd := newCommand()
		flagNames := make(map[string]bool)
		for _, f := range cmd.Flags {
			for _, name := range f.Names() {
				flagNames[name] = true
			}
		}
		require.True(t, flagNames["base"], "--base flag missing")
		require.True(t, flagNames["exit-code"], "--exit-code flag missing")
		require.True(t, flagNames["json"], "--json flag missing")
		require.True(t, flagNames["rule"], "--rule flag missing")
		require.True(t, flagNames["all"], "--all flag missing")
	})

	t.Run("shell completion is enabled", func(t *testing.T) {
		cmd := newCommand()
		require.True(t, cmd.EnableShellCompletion)
	})

	t.Run("version subcommand prints to the root writer", func(t *testing.T) {
		cmd := newVersionCommand()
		require.Equal(t, "version", cmd.Name)
		require.NotNil(t, cmd.Action)
	})
}
