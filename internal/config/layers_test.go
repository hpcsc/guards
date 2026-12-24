//go:build unit

package config_test

import (
	"testing"

	"github.com/hpcsc/guards/internal/config"
	"github.com/stretchr/testify/require"
)

func TestLayers(t *testing.T) {
	t.Run("parse", func(t *testing.T) {
		t.Run("the example config yields the layer order and map", func(t *testing.T) {
			doc := []byte(`layers:
  order: [domain, application, infrastructure]
  map:
    domain:         ["internal/domain/", "internal/model/"]
    application:    ["internal/app/", "internal/http/"]
    infrastructure: ["internal/postgres/", "internal/kafka/"]

checks:
  - no-import-up
  - no-cycles

scripts:
  - .guards/scripts/check-own-conventions
`)

			layers, err := config.Parse(doc)
			require.NoError(t, err)
			require.Equal(t, []string{"domain", "application", "infrastructure"}, layers.Order)
			require.Equal(t, map[string][]string{
				"domain":         {"internal/domain/", "internal/model/"},
				"application":    {"internal/app/", "internal/http/"},
				"infrastructure": {"internal/postgres/", "internal/kafka/"},
			}, layers.Map)
		})

		t.Run("a missing layers key is a parse error", func(t *testing.T) {
			_, err := config.Parse([]byte("checks:\n  - no-cycles\n"))
			require.ErrorContains(t, err, "layers")
		})

		t.Run("malformed YAML surfaces the parse error", func(t *testing.T) {
			_, err := config.Parse([]byte("layers: [unclosed\n"))
			require.ErrorContains(t, err, "yaml:")
		})
	})
}
