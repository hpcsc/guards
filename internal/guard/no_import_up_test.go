//go:build unit

package guard_test

import (
	"testing"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/hpcsc/guards/internal/model"
	"github.com/stretchr/testify/require"
)

func TestNoImportUp(t *testing.T) {
	threeLayers := config.Layers{
		Order: []string{"cli", "core", "foundation"},
		Map: map[string][]string{
			"cli":        {"cmd/", "internal/cli/"},
			"core":       {"internal/adapter/", "internal/guard/"},
			"foundation": {"internal/config/", "internal/greeting/", "internal/model/"},
		},
	}

	t.Run("an added depends whose from layer is after to in the order produces a finding", func(t *testing.T) {
		added := []model.Depends{
			{From: "github.com/hpcsc/guards/internal/config", To: "github.com/hpcsc/guards/internal/cli", SourceFile: "internal/config/load.go", SourceLine: 5},
		}
		head := model.Model{
			Modules: []model.Module{
				{ID: "github.com/hpcsc/guards/internal/config", Layer: "foundation"},
				{ID: "github.com/hpcsc/guards/internal/cli", Layer: "cli"},
			},
		}

		findings := guard.NoImportUp(added, head, threeLayers)
		require.Len(t, findings, 1)
	})

	t.Run("an added depends whose from layer is before to in the order produces no finding", func(t *testing.T) {
		added := []model.Depends{
			{From: "github.com/hpcsc/guards/internal/cli", To: "github.com/hpcsc/guards/internal/guard", SourceFile: "internal/cli/root.go", SourceLine: 10},
		}
		head := model.Model{
			Modules: []model.Module{
				{ID: "github.com/hpcsc/guards/internal/cli", Layer: "cli"},
				{ID: "github.com/hpcsc/guards/internal/guard", Layer: "core"},
			},
		}

		findings := guard.NoImportUp(added, head, threeLayers)
		require.Empty(t, findings)
	})

	t.Run("an added depends from a layer to the same layer produces no finding", func(t *testing.T) {
		added := []model.Depends{
			{From: "github.com/hpcsc/guards/internal/cli/release", To: "github.com/hpcsc/guards/internal/cli/version"},
		}
		head := model.Model{
			Modules: []model.Module{
				{ID: "github.com/hpcsc/guards/internal/cli/release", Layer: "cli"},
				{ID: "github.com/hpcsc/guards/internal/cli/version", Layer: "cli"},
			},
		}

		findings := guard.NoImportUp(added, head, threeLayers)
		require.Empty(t, findings)
	})

	t.Run("an added depends where from has no layer produces no finding", func(t *testing.T) {
		added := []model.Depends{
			{From: "github.com/hpcsc/guards/internal/unknown", To: "github.com/hpcsc/guards/internal/cli"},
		}
		head := model.Model{
			Modules: []model.Module{
				{ID: "github.com/hpcsc/guards/internal/unknown", Layer: ""},
				{ID: "github.com/hpcsc/guards/internal/cli", Layer: "cli"},
			},
		}

		findings := guard.NoImportUp(added, head, threeLayers)
		require.Empty(t, findings)
	})

	t.Run("an added depends where to has no layer produces no finding", func(t *testing.T) {
		added := []model.Depends{
			{From: "github.com/hpcsc/guards/internal/cli", To: "github.com/hpcsc/guards/internal/unknown"},
		}
		head := model.Model{
			Modules: []model.Module{
				{ID: "github.com/hpcsc/guards/internal/cli", Layer: "cli"},
				{ID: "github.com/hpcsc/guards/internal/unknown", Layer: ""},
			},
		}

		findings := guard.NoImportUp(added, head, threeLayers)
		require.Empty(t, findings)
	})

	t.Run("findings", func(t *testing.T) {
		t.Run("a finding carries the file, line, check name, and the two layers", func(t *testing.T) {
			added := []model.Depends{
				{From: "github.com/hpcsc/guards/internal/config", To: "github.com/hpcsc/guards/internal/cli", SourceFile: "internal/config/load.go", SourceLine: 5},
			}
			head := model.Model{
				Modules: []model.Module{
					{ID: "github.com/hpcsc/guards/internal/config", Layer: "foundation"},
					{ID: "github.com/hpcsc/guards/internal/cli", Layer: "cli"},
				},
			}

			findings := guard.NoImportUp(added, head, threeLayers)
			require.Len(t, findings, 1)
			f := findings[0]
			require.Equal(t, "internal/config/load.go", f.File)
			require.Equal(t, 5, f.Line)
			require.Equal(t, "no-import-up", f.Check)
			require.Equal(t, "foundation", f.FromLayer)
			require.Equal(t, "cli", f.ToLayer)
		})
	})
}
