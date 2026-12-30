//go:build unit

package guard_test

import (
	"testing"

	"github.com/hpcsc/guards/internal/guard"
	"github.com/stretchr/testify/require"
)

func TestBuiltInKinds(t *testing.T) {
	expected := []guard.Kind{
		{Name: "no-import-up", Engine: "adapter"},
		{Name: "file-named-for-type", Engine: "adapter"},
		{Name: "forbid-name", Engine: "ast-grep"},
		{Name: "require-pattern", Engine: "ast-grep"},
	}

	t.Run("lists adapter kinds with their engine", func(t *testing.T) {
		require.Equal(t, []guard.Kind{
			{Name: "no-import-up", Engine: "adapter"},
			{Name: "file-named-for-type", Engine: "adapter"},
		}, guard.BuiltInKinds()[:2])
	})

	t.Run("lists ast-grep kinds with their engine", func(t *testing.T) {
		require.Equal(t, []guard.Kind{
			{Name: "forbid-name", Engine: "ast-grep"},
			{Name: "require-pattern", Engine: "ast-grep"},
		}, guard.BuiltInKinds()[2:])
	})

	t.Run("returns the same kinds and engines in the same order on repeated calls", func(t *testing.T) {
		require.Equal(t, expected, guard.BuiltInKinds())
		require.Equal(t, guard.BuiltInKinds(), guard.BuiltInKinds())
	})

	t.Run("caller mutation does not change the built-in kinds", func(t *testing.T) {
		kinds := guard.BuiltInKinds()
		kinds[0] = guard.Kind{Name: "changed", Engine: "changed"}
		require.Equal(t, expected, guard.BuiltInKinds())
	})

	t.Run("every ast-grep kind is accepted by convention-checker construction", func(t *testing.T) {
		for _, kind := range guard.BuiltInKinds() {
			if kind.Engine != "ast-grep" {
				continue
			}
			_, err := guard.NewConventionChecker(guard.ConventionConfig{Kind: kind.Name})
			require.NoError(t, err, "kind %q", kind.Name)
		}
		_, err := guard.NewConventionChecker(guard.ConventionConfig{Kind: "unknown-kind"})
		require.Error(t, err)
	})
}
