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

	t.Run("validate", func(t *testing.T) {
		t.Run("a valid layer declaration passes", func(t *testing.T) {
			layers, err := config.Parse([]byte(`layers:
  order: [domain, application, infrastructure]
  map:
    domain:         ["internal/domain/", "internal/model/"]
    application:    ["internal/app/", "internal/http/"]
    infrastructure: ["internal/postgres/", "internal/kafka/"]
`))
			require.NoError(t, err)
			require.NoError(t, layers.Validate())
		})

		t.Run("a wildcard folder prefix passes", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map:   map[string][]string{"domain": {"internal/*/domain/"}},
			}
			require.NoError(t, layers.Validate())
		})

		t.Run("an empty layer order is refused", func(t *testing.T) {
			layers := config.Layers{
				Map: map[string][]string{"domain": {"internal/domain/"}},
			}
			err := layers.Validate()
			require.ErrorContains(t, err, "empty layer order")
		})

		t.Run("a map key outside the order is refused", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map: map[string][]string{
					"domain":         {"internal/domain/"},
					"infrastructure": {"internal/postgres/"},
				},
			}
			err := layers.Validate()
			require.ErrorContains(t, err, "infrastructure")
		})

		t.Run("a layer in the order without a map entry is refused", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain", "application"},
				Map:   map[string][]string{"domain": {"internal/domain/"}},
			}
			err := layers.Validate()
			require.ErrorContains(t, err, "application")
		})

		t.Run("a layer with no globs is refused", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map:   map[string][]string{"domain": {}},
			}
			err := layers.Validate()
			require.ErrorContains(t, err, "domain")
		})

		t.Run("the second glob of a layer is checked too", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map:   map[string][]string{"domain": {"internal/domain/", "internal/model"}},
			}
			err := layers.Validate()
			require.ErrorContains(t, err, "internal/model")
		})

		t.Run("a glob that is not a folder prefix is refused", func(t *testing.T) {
			cases := []struct {
				name string
				glob string
			}{
				{name: "without trailing slash", glob: "internal/domain"},
				{name: "with leading slash", glob: "/internal/domain/"},
				{name: "with parent traversal", glob: "internal/../domain/"},
				{name: "with current directory segment", glob: "internal/./domain/"},
				{name: "with empty segment", glob: "internal//domain/"},
				{name: "with invalid pattern", glob: "internal/[unclosed/"},
				{name: "pointing at a file", glob: "internal/domain/*.go"},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					layers := config.Layers{
						Order: []string{"domain"},
						Map:   map[string][]string{"domain": {tc.glob}},
					}
					err := layers.Validate()
					require.ErrorContains(t, err, tc.glob)
					require.ErrorContains(t, err, "folder prefix")
				})
			}
		})
	})
}
