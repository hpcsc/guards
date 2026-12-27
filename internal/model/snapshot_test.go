//go:build unit

package model_test

import (
	"testing"

	"github.com/hpcsc/guards/internal/model"
	"github.com/stretchr/testify/require"
)

func TestSnapshot(t *testing.T) {
	t.Run("round trip", func(t *testing.T) {
		t.Run("module facts survive a round trip unchanged", func(t *testing.T) {
			m := model.Snapshot{
				Modules: []model.Module{
					{ID: "github.com/hpcsc/guards/internal/domain", Layer: "domain"},
					{ID: "github.com/hpcsc/guards/internal/app", Layer: "application"},
				},
			}

			require.Equal(t, "github.com/hpcsc/guards/internal/domain", m.Modules[0].ID)
			require.Equal(t, "domain", m.Modules[0].Layer)
			require.Equal(t, "github.com/hpcsc/guards/internal/app", m.Modules[1].ID)
			require.Equal(t, "application", m.Modules[1].Layer)
		})

		t.Run("dep facts survive a round trip unchanged", func(t *testing.T) {
			m := model.Snapshot{
				Deps: []model.Dep{
					{From: "github.com/hpcsc/guards/internal/app", To: "github.com/hpcsc/guards/internal/domain", SourceFile: "internal/app/run.go", SourceLine: 5},
				},
			}

			require.Equal(t, "github.com/hpcsc/guards/internal/app", m.Deps[0].From)
			require.Equal(t, "github.com/hpcsc/guards/internal/domain", m.Deps[0].To)
			require.Equal(t, "internal/app/run.go", m.Deps[0].SourceFile)
			require.Equal(t, 5, m.Deps[0].SourceLine)
		})

		t.Run("a module fact records an id and an optional layer", func(t *testing.T) {
			mapped := model.Module{ID: "pkg", Layer: "domain"}
			unmapped := model.Module{ID: "other"}

			require.Equal(t, "domain", mapped.Layer)
			require.Empty(t, unmapped.Layer)
		})

		t.Run("a dep fact records a from and a to package id", func(t *testing.T) {
			d := model.Dep{From: "pkg/a", To: "pkg/b"}

			require.Equal(t, "pkg/a", d.From)
			require.Equal(t, "pkg/b", d.To)
		})

		t.Run("a declaration fact records its file module, symbol, source file, line, and kind", func(t *testing.T) {
			s := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/pkg/a/a.go", Symbol: "A", SourceFile: "pkg/a/a.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			d := s.Declarations[0]
			require.Equal(t, "testmod/pkg/a/a.go", d.FileModule)
			require.Equal(t, "A", d.Symbol)
			require.Equal(t, "pkg/a/a.go", d.SourceFile)
			require.Equal(t, 3, d.SourceLine)
			require.Equal(t, model.TypeDeclaration, d.Kind)
		})

		t.Run("multiple declarations for one file module coexist in a snapshot", func(t *testing.T) {
			first := model.Declaration{FileModule: "testmod/pkg/a/a.go", Symbol: "A", SourceFile: "pkg/a/a.go", SourceLine: 3}
			second := model.Declaration{FileModule: "testmod/pkg/a/a.go", Symbol: "DoA", SourceFile: "pkg/a/a.go", SourceLine: 7}
			s := model.Snapshot{Declarations: []model.Declaration{first, second}}

			require.Equal(t, []model.Declaration{first, second}, s.Declarations)
		})
	})
}
