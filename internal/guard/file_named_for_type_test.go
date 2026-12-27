//go:build unit

package guard_test

import (
	"testing"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/hpcsc/guards/internal/model"
	"github.com/stretchr/testify/require"
)

func TestFileNamedForType(t *testing.T) {
	t.Run("select changed file modules", func(t *testing.T) {
		t.Run("inspects a file module with an added declaration fact once", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Another", SourceFile: "internal/config/loader.go", SourceLine: 7},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Another", SourceFile: "internal/config/loader.go", SourceLine: 7},
				},
			}

			findings := guard.FileNamedForType{Guideline: "naming.md"}.Check(diff, head, config.Layers{})

			require.Equal(t, []guard.Finding{{
				File:      "internal/config/loader.go",
				Line:      3,
				Check:     "file-named-for-type",
				Guideline: "naming.md",
			}}, findings)
		})

		t.Run("inspects a file module with a removed declaration fact", func(t *testing.T) {
			diff := model.Diff{
				RemovedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 7},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Equal(t, []guard.Finding{{
				File:  "internal/config/loader.go",
				Line:  7,
				Check: "file-named-for-type",
			}}, findings)
		})

		t.Run("does not inspect a file module with no changed declaration facts", func(t *testing.T) {
			diff := model.Diff{}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("does not report a file module with no declarations in the head snapshot", func(t *testing.T) {
			diff := model.Diff{
				RemovedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3},
				},
			}
			head := model.Snapshot{}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("reports one finding per changed file module when multiple modules change", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Another", SourceFile: "internal/config/parser.go", SourceLine: 9},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Another", SourceFile: "internal/config/parser.go", SourceLine: 9},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.ElementsMatch(t, []guard.Finding{
				{File: "internal/config/loader.go", Line: 3, Check: "file-named-for-type"},
				{File: "internal/config/parser.go", Line: 9, Check: "file-named-for-type"},
			}, findings)
		})

		t.Run("does not inspect a module twice when it appears in added and removed facts", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3},
				},
				RemovedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Old", SourceFile: "internal/config/loader.go", SourceLine: 1},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Older", SourceFile: "internal/config/loader.go", SourceLine: 2},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Parser", SourceFile: "internal/config/parser.go", SourceLine: 1},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Parser2", SourceFile: "internal/config/parser.go", SourceLine: 2},
					{FileModule: "testmod/internal/config/reader.go", Symbol: "Reader", SourceFile: "internal/config/reader.go", SourceLine: 1},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Another", SourceFile: "internal/config/parser.go", SourceLine: 9},
					{FileModule: "testmod/internal/config/reader.go", Symbol: "Another", SourceFile: "internal/config/reader.go", SourceLine: 9},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.ElementsMatch(t, []guard.Finding{
				{File: "internal/config/loader.go", Line: 3, Check: "file-named-for-type"},
				{File: "internal/config/parser.go", Line: 9, Check: "file-named-for-type"},
				{File: "internal/config/reader.go", Line: 9, Check: "file-named-for-type"},
			}, findings)
		})
	})
}
