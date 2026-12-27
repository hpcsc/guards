//go:build unit

package core_test

import (
	"errors"
	"testing"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/core"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/hpcsc/guards/internal/model"
	"github.com/stretchr/testify/require"
)

var errStub = errors.New("stub error")

type stubAdapter struct {
	baseSnapshot model.Snapshot
	headSnapshot model.Snapshot
	baseErr      error
	headErr      error
	headAtErr    error
}

func (s *stubAdapter) Snapshot(_ config.Layers) (model.Snapshot, error) {
	return s.headSnapshot, s.headErr
}

func (s *stubAdapter) SnapshotAt(ref string, _ config.Layers) (model.Snapshot, error) {
	if ref == "base" {
		return s.baseSnapshot, s.baseErr
	}
	return s.headSnapshot, s.headAtErr
}

var layers = config.Layers{
	Order: []string{"cli", "foundation"},
	Map:   map[string][]string{"cli": {"cmd/"}, "foundation": {"internal/"}},
}

func alwaysFinding(diff model.Diff, _ model.Snapshot, _ config.Layers) []guard.Finding {
	if len(diff.AddedDeps) == 0 {
		return nil
	}
	return []guard.Finding{{Check: "always", File: "x.go", Line: 1}}
}

func neverFinding(_ model.Diff, _ model.Snapshot, _ config.Layers) []guard.Finding {
	return nil
}

func TestRunner(t *testing.T) {
	t.Run("run", func(t *testing.T) {
		t.Run("builds models at base and head, diffs them, and runs every guard", func(t *testing.T) {
			adapter := &stubAdapter{
				baseSnapshot: model.Snapshot{
					Deps: []model.Dep{{From: "testmod/internal/a", To: "testmod/cmd/b"}},
				},
				headSnapshot: model.Snapshot{
					Modules: []model.Module{
						{ID: "testmod/internal/a", Layer: "foundation"},
						{ID: "testmod/cmd/b", Layer: "cli"},
					},
					// same depends as base — nothing added, so guard sees nothing
				},
			}

			runner := core.NewRunner(adapter, neverFinding)
			findings, err := runner.Run("base", "head", false, false, layers)
			require.NoError(t, err)
			require.Empty(t, findings)
		})

		t.Run("when head is the working tree, uses Model", func(t *testing.T) {
			adapter := &stubAdapter{
				baseSnapshot: model.Snapshot{},
				headSnapshot: model.Snapshot{
					Deps: []model.Dep{{From: "testmod/foundation/x", To: "testmod/cli/y"}},
					Modules: []model.Module{
						{ID: "testmod/foundation/x", Layer: "foundation"},
						{ID: "testmod/cli/y", Layer: "cli"},
					},
				},
			}

			runner := core.NewRunner(adapter, alwaysFinding)
			findings, err := runner.Run("base", "", true, false, layers)
			require.NoError(t, err)
			require.Len(t, findings, 1)
			require.Equal(t, "always", findings[0].Check)
		})

		t.Run("a guard receives added and removed facts computed from base and head", func(t *testing.T) {
			sharedDep := model.Dep{From: "testmod/internal/a", To: "testmod/cmd/b"}
			addedDep := model.Dep{From: "testmod/internal/x", To: "testmod/cli/y"}
			sharedDecl := model.Declaration{FileModule: "testmod/internal/shared.go", Symbol: "Shared", SourceFile: "internal/shared.go", SourceLine: 2}
			addedDecl := model.Declaration{FileModule: "testmod/internal/added.go", Symbol: "Added", SourceFile: "internal/added.go", SourceLine: 4}
			removedDecl := model.Declaration{FileModule: "testmod/internal/removed.go", Symbol: "Removed", SourceFile: "internal/removed.go", SourceLine: 6}

			baseSnapshot := model.Snapshot{
				Deps:         []model.Dep{sharedDep},
				Declarations: []model.Declaration{sharedDecl, removedDecl},
			}
			headSnapshot := model.Snapshot{
				Deps:         []model.Dep{sharedDep, addedDep},
				Declarations: []model.Declaration{sharedDecl, addedDecl},
				Modules: []model.Module{
					{ID: "testmod/internal/a", Layer: "foundation"},
					{ID: "testmod/internal/x", Layer: "foundation"},
					{ID: "testmod/cli/y", Layer: "cli"},
				},
			}
			adapter := &stubAdapter{
				baseSnapshot: baseSnapshot,
				headSnapshot: headSnapshot,
			}

			var gotDiff model.Diff
			var gotHead model.Snapshot
			capture := func(diff model.Diff, head model.Snapshot, _ config.Layers) []guard.Finding {
				gotDiff = diff
				gotHead = head
				return nil
			}

			runner := core.NewRunner(adapter, capture)
			_, err := runner.Run("base", "head", false, false, layers)
			require.NoError(t, err)
			require.Equal(t, model.Diff{
				AddedDeps:           []model.Dep{addedDep},
				AddedDeclarations:   []model.Declaration{addedDecl},
				RemovedDeclarations: []model.Declaration{removedDecl},
			}, gotDiff)
			require.Equal(t, headSnapshot, gotHead)
		})

		t.Run("all mode feeds every head depend and declaration to the guard as added", func(t *testing.T) {
			dep := model.Dep{From: "testmod/internal/a", To: "testmod/cmd/b"}
			decl := model.Declaration{FileModule: "testmod/internal/a.go", Symbol: "A", SourceFile: "internal/a.go", SourceLine: 3}
			headSnapshot := model.Snapshot{
				Deps:         []model.Dep{dep},
				Declarations: []model.Declaration{decl},
			}
			adapter := &stubAdapter{
				baseSnapshot: model.Snapshot{Deps: []model.Dep{dep}, Declarations: []model.Declaration{decl}},
				headSnapshot: headSnapshot,
			}

			var gotDiff model.Diff
			capture := func(diff model.Diff, _ model.Snapshot, _ config.Layers) []guard.Finding {
				gotDiff = diff
				return nil
			}

			runner := core.NewRunner(adapter, capture)
			_, err := runner.Run("base", "head", false, true, layers)
			require.NoError(t, err)
			require.Equal(t, model.Diff{
				AddedDeps:         []model.Dep{dep},
				AddedDeclarations: []model.Declaration{decl},
			}, gotDiff)
		})

		t.Run("a new depend not in base reaches the guard", func(t *testing.T) {
			adapter := &stubAdapter{
				baseSnapshot: model.Snapshot{},
				headSnapshot: model.Snapshot{
					Deps: []model.Dep{{From: "testmod/foundation/x", To: "testmod/cli/y"}},
					Modules: []model.Module{
						{ID: "testmod/foundation/x", Layer: "foundation"},
						{ID: "testmod/cli/y", Layer: "cli"},
					},
				},
			}

			runner := core.NewRunner(adapter, alwaysFinding)
			findings, err := runner.Run("base", "head", false, false, layers)
			require.NoError(t, err)
			require.Len(t, findings, 1)
		})

		t.Run("all mode feeds every head depend to the guard", func(t *testing.T) {
			adapter := &stubAdapter{
				baseSnapshot: model.Snapshot{
					Deps: []model.Dep{{From: "testmod/internal/a", To: "testmod/cmd/b"}},
				},
				headSnapshot: model.Snapshot{
					Deps: []model.Dep{{From: "testmod/internal/a", To: "testmod/cmd/b"}},
					Modules: []model.Module{
						{ID: "testmod/internal/a", Layer: "foundation"},
						{ID: "testmod/cmd/b", Layer: "cli"},
					},
				},
			}

			runner := core.NewRunner(adapter, alwaysFinding)
			findings, err := runner.Run("base", "head", false, true, layers)
			require.NoError(t, err)
			require.Len(t, findings, 1)
		})

		t.Run("a depend present at both base and head is not added", func(t *testing.T) {
			shared := model.Dep{From: "testmod/foundation/x", To: "testmod/cli/y"}
			adapter := &stubAdapter{
				baseSnapshot: model.Snapshot{
					Deps: []model.Dep{shared},
				},
				headSnapshot: model.Snapshot{
					Deps: []model.Dep{shared},
					Modules: []model.Module{
						{ID: "testmod/foundation/x", Layer: "foundation"},
						{ID: "testmod/cli/y", Layer: "cli"},
					},
				},
			}

			runner := core.NewRunner(adapter, alwaysFinding)
			findings, err := runner.Run("base", "head", false, false, layers)
			require.NoError(t, err)
			require.Empty(t, findings)
		})

		t.Run("collects findings from multiple guards", func(t *testing.T) {
			adapter := &stubAdapter{
				baseSnapshot: model.Snapshot{},
				headSnapshot: model.Snapshot{
					Deps: []model.Dep{{From: "testmod/foundation/x", To: "testmod/cli/y"}},
					Modules: []model.Module{
						{ID: "testmod/foundation/x", Layer: "foundation"},
						{ID: "testmod/cli/y", Layer: "cli"},
					},
				},
			}

			runner := core.NewRunner(adapter, alwaysFinding, alwaysFinding)
			findings, err := runner.Run("base", "head", false, false, layers)
			require.NoError(t, err)
			require.Len(t, findings, 2)
		})

		t.Run("base model failure surfaces the error with the ref", func(t *testing.T) {
			adapter := &stubAdapter{
				baseErr: errStub,
			}

			runner := core.NewRunner(adapter, neverFinding)
			_, err := runner.Run("base", "head", false, false, layers)
			require.ErrorIs(t, err, errStub)
			require.Contains(t, err.Error(), "base")
		})

		t.Run("head model failure at working tree surfaces the error", func(t *testing.T) {
			adapter := &stubAdapter{
				headErr: errStub,
			}

			runner := core.NewRunner(adapter, neverFinding)
			_, err := runner.Run("base", "", true, false, layers)
			require.ErrorIs(t, err, errStub)
			require.Contains(t, err.Error(), "working tree")
		})

		t.Run("head model failure at a ref surfaces the error with the ref", func(t *testing.T) {
			adapter := &stubAdapter{
				headAtErr: errStub,
			}

			runner := core.NewRunner(adapter, neverFinding)
			_, err := runner.Run("base", "head", false, false, layers)
			require.ErrorIs(t, err, errStub)
			require.Contains(t, err.Error(), "head")
		})
	})
}
