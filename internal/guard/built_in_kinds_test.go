//go:build unit

package guard

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuiltInKindsConventionAgreement(t *testing.T) {
	t.Run("every convention kind accepted by NewConventionChecker is a BuiltInKinds ast-grep kind", func(t *testing.T) {
		kindEngines := make(map[string]string)
		for _, kind := range BuiltInKinds() {
			kindEngines[kind.Name] = kind.Engine
		}
		for name := range conventionsByKind {
			require.Equal(t, "ast-grep", kindEngines[name], "kind %q missing from BuiltInKinds or wrong engine", name)
		}
	})
}
