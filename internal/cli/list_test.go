//go:build unit

package cli

import (
	"testing"

	"github.com/hpcsc/guards/internal/guard"
	"github.com/stretchr/testify/require"
)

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
