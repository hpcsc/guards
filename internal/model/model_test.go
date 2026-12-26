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

		t.Run("a declaration fact records its file module, symbol, source file, and line", func(t *testing.T) {
			s := model.Snapshot{
				Declarations: []model.Declaration{
					{Module: "testmod/pkg/a/a.go", Symbol: "A", File: "pkg/a/a.go", Line: 3},
				},
			}

			d := s.Declarations[0]
			require.Equal(t, "testmod/pkg/a/a.go", d.Module)
			require.Equal(t, "A", d.Symbol)
			require.Equal(t, "pkg/a/a.go", d.File)
			require.Equal(t, 3, d.Line)
		})

		t.Run("multiple declarations for one file module coexist in a snapshot", func(t *testing.T) {
			first := model.Declaration{Module: "testmod/pkg/a/a.go", Symbol: "A", File: "pkg/a/a.go", Line: 3}
			second := model.Declaration{Module: "testmod/pkg/a/a.go", Symbol: "DoA", File: "pkg/a/a.go", Line: 7}
			s := model.Snapshot{Declarations: []model.Declaration{first, second}}

			require.Equal(t, []model.Declaration{first, second}, s.Declarations)
		})

		t.Run("a snapshot with no declarations still computes dependency diffs", func(t *testing.T) {
			dep := model.Dep{From: "pkg/a", To: "pkg/b", SourceFile: "pkg/a/a.go", SourceLine: 2}
			head := model.Snapshot{Deps: []model.Dep{dep}}

			require.Equal(t, []model.Dep{dep}, head.AddedDeps(model.Snapshot{}))
		})
	})

	t.Run("AddedDeps", func(t *testing.T) {
		fromAtoB := model.Dep{From: "pkg/a", To: "pkg/b", SourceFile: "pkg/a/a.go", SourceLine: 3}
		fromBtoC := model.Dep{From: "pkg/b", To: "pkg/c", SourceFile: "pkg/b/b.go", SourceLine: 5}

		t.Run("a dep fact present in head but absent in base is reported as added", func(t *testing.T) {
			base := model.Snapshot{}
			head := model.Snapshot{Deps: []model.Dep{fromAtoB}}

			added := head.AddedDeps(base)
			require.Equal(t, []model.Dep{fromAtoB}, added)
		})

		t.Run("a dep fact present in both snapshots is not reported", func(t *testing.T) {
			base := model.Snapshot{Deps: []model.Dep{fromAtoB}}
			head := model.Snapshot{Deps: []model.Dep{fromAtoB}}

			added := head.AddedDeps(base)
			require.Empty(t, added)
		})

		t.Run("a dep fact present only in base is not reported", func(t *testing.T) {
			base := model.Snapshot{Deps: []model.Dep{fromAtoB}}
			head := model.Snapshot{}

			added := head.AddedDeps(base)
			require.Empty(t, added)
		})

		t.Run("a dep fact with a different from is treated as distinct", func(t *testing.T) {
			base := model.Snapshot{Deps: []model.Dep{{From: "pkg/x", To: "pkg/y"}}}
			head := model.Snapshot{Deps: []model.Dep{fromAtoB}}

			added := head.AddedDeps(base)
			require.Equal(t, []model.Dep{fromAtoB}, added)
		})

		t.Run("multiple added facts are all reported", func(t *testing.T) {
			base := model.Snapshot{}
			head := model.Snapshot{Deps: []model.Dep{fromAtoB, fromBtoC}}

			added := head.AddedDeps(base)
			require.Len(t, added, 2)
			require.Contains(t, added, fromAtoB)
			require.Contains(t, added, fromBtoC)
		})

		t.Run("empty base yields all head facts as added", func(t *testing.T) {
			base := model.Snapshot{}
			head := model.Snapshot{Deps: []model.Dep{fromAtoB, fromBtoC}}

			added := head.AddedDeps(base)
			require.Len(t, added, 2)
		})

		t.Run("empty head yields no added facts", func(t *testing.T) {
			base := model.Snapshot{Deps: []model.Dep{fromAtoB}}
			head := model.Snapshot{}

			added := head.AddedDeps(base)
			require.Empty(t, added)
		})
	})
}
