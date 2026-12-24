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

		t.Run("a layer with no prefixes is refused", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map:   map[string][]string{"domain": {}},
			}
			err := layers.Validate()
			require.ErrorContains(t, err, "domain")
		})

		t.Run("the second prefix of a layer is checked too", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map:   map[string][]string{"domain": {"internal/domain/", "internal/model"}},
			}
			err := layers.Validate()
			require.ErrorContains(t, err, "internal/model")
		})

		t.Run("a prefix that is not a folder prefix is refused", func(t *testing.T) {
			cases := []struct {
				name   string
				prefix string
			}{
				{name: "without trailing slash", prefix: "internal/domain"},
				{name: "with leading slash", prefix: "/internal/domain/"},
				{name: "with parent traversal", prefix: "internal/../domain/"},
				{name: "with current directory segment", prefix: "internal/./domain/"},
				{name: "with empty segment", prefix: "internal//domain/"},
				{name: "with invalid pattern", prefix: "internal/[unclosed/"},
				{name: "pointing at a file", prefix: "internal/domain/*.go"},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					layers := config.Layers{
						Order: []string{"domain"},
						Map:   map[string][]string{"domain": {tc.prefix}},
					}
					err := layers.Validate()
					require.ErrorContains(t, err, tc.prefix)
					require.ErrorContains(t, err, "folder prefix")
				})
			}
		})
	})

	t.Run("resolve", func(t *testing.T) {
		threeLayers := config.Layers{
			Order: []string{"domain", "application", "infrastructure"},
			Map: map[string][]string{
				"domain":         {"internal/domain/", "internal/model/"},
				"application":    {"internal/app/", "internal/http/"},
				"infrastructure": {"internal/postgres/", "internal/kafka/"},
			},
		}

		t.Run("a path under a mapped prefix resolves to that layer", func(t *testing.T) {
			cases := []struct {
				path  string
				layer string
			}{
				{path: "internal/domain/order", layer: "domain"},
				{path: "internal/model/order", layer: "domain"},
				{path: "internal/app/run", layer: "application"},
				{path: "internal/http/handler", layer: "application"},
				{path: "internal/postgres/store", layer: "infrastructure"},
				{path: "internal/kafka/publisher", layer: "infrastructure"},
			}
			for _, tc := range cases {
				t.Run(tc.path, func(t *testing.T) {
					layer, ok := threeLayers.LayerFor(tc.path)
					require.True(t, ok)
					require.Equal(t, tc.layer, layer)
				})
			}
		})

		t.Run("a prefix anchors at the start of the path, not inside it", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map:   map[string][]string{"domain": {"internal/domain/"}},
			}
			layer, ok := layers.LayerFor("github.com/thirdparty/lib/internal/domain/order")
			require.False(t, ok)
			require.Empty(t, layer)
		})

		t.Run("a wildcard folder prefix resolves matching paths", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"domain"},
				Map:   map[string][]string{"domain": {"internal/*/domain/"}},
			}
			layer, ok := layers.LayerFor("internal/order/domain/model")
			require.True(t, ok)
			require.Equal(t, "domain", layer)
		})

		t.Run("a path equal to the prefix resolves to that layer", func(t *testing.T) {
			layer, ok := threeLayers.LayerFor("internal/domain")
			require.True(t, ok)
			require.Equal(t, "domain", layer)
		})

		t.Run("a single-segment prefix resolves to its layer", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"internal"},
				Map:   map[string][]string{"internal": {"internal/"}},
			}
			layer, ok := layers.LayerFor("internal")
			require.True(t, ok)
			require.Equal(t, "internal", layer)
		})

		t.Run("a path no prefix matches resolves to no layer", func(t *testing.T) {
			layer, ok := threeLayers.LayerFor("cmd/guards")
			require.False(t, ok)
			require.Empty(t, layer)
		})

		t.Run("a prefix only matches at a folder boundary", func(t *testing.T) {
			layer, ok := threeLayers.LayerFor("internal/domain_extra/order")
			require.False(t, ok)
			require.Empty(t, layer)
		})

		t.Run("a path shorter than the prefix resolves to no layer", func(t *testing.T) {
			layer, ok := threeLayers.LayerFor("internal")
			require.False(t, ok)
			require.Empty(t, layer)
		})

		t.Run("overlapping prefixes resolve deterministically to the most specific one", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"broad", "specific"},
				Map: map[string][]string{
					"broad":    {"internal/"},
					"specific": {"internal/domain/"},
				},
			}
			layer, ok := layers.LayerFor("internal/domain/order")
			require.True(t, ok)
			require.Equal(t, "specific", layer)
			again, ok := layers.LayerFor("internal/domain/order")
			require.True(t, ok)
			require.Equal(t, layer, again)
		})

		t.Run("equally specific prefixes break ties by layer order", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"first", "second"},
				Map: map[string][]string{
					"first":  {"internal/domain/"},
					"second": {"internal/domain/"},
				},
			}
			layer, ok := layers.LayerFor("internal/domain/order")
			require.True(t, ok)
			require.Equal(t, "first", layer)
		})
	})
}
