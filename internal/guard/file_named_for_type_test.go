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
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Another", SourceFile: "internal/config/loader.go", SourceLine: 7, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Another", SourceFile: "internal/config/loader.go", SourceLine: 7, Kind: model.TypeDeclaration},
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
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 7, Kind: model.TypeDeclaration},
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
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("does not report a file module with no declarations in the head snapshot", func(t *testing.T) {
			diff := model.Diff{
				RemovedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("reports one finding per changed file module when multiple modules change", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Another", SourceFile: "internal/config/parser.go", SourceLine: 9, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Another", SourceFile: "internal/config/parser.go", SourceLine: 9, Kind: model.TypeDeclaration},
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
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
				RemovedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Old", SourceFile: "internal/config/loader.go", SourceLine: 1, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Older", SourceFile: "internal/config/loader.go", SourceLine: 2, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Parser", SourceFile: "internal/config/parser.go", SourceLine: 1, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Parser2", SourceFile: "internal/config/parser.go", SourceLine: 2, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/reader.go", Symbol: "Reader", SourceFile: "internal/config/reader.go", SourceLine: 1, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/parser.go", Symbol: "Another", SourceFile: "internal/config/parser.go", SourceLine: 9, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/reader.go", Symbol: "Another", SourceFile: "internal/config/reader.go", SourceLine: 9, Kind: model.TypeDeclaration},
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

	t.Run("compare file base names against declared symbol names", func(t *testing.T) {
		t.Run("reports no finding when a declared type matches the file base name case-insensitively", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("ignores case differences and underscores between the base name and the declared type", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/http_client.go", Symbol: "HTTPClient", SourceFile: "internal/config/http_client.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/http_client.go", Symbol: "HTTPClient", SourceFile: "internal/config/http_client.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("matches a declaration after a non-matching declaration", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 7, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 7, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("treats A and Z as the same letter in either case", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/az.go", Symbol: "AZ", SourceFile: "internal/config/az.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/az.go", Symbol: "AZ", SourceFile: "internal/config/az.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("does not ignore the first character when comparing names", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/ab.go", Symbol: "B", SourceFile: "internal/config/ab.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/ab.go", Symbol: "B", SourceFile: "internal/config/ab.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Len(t, findings, 1)
		})

		t.Run("does not change non-letter characters when comparing names", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/0foo.go", Symbol: "Pfoo", SourceFile: "internal/config/0foo.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/0foo.go", Symbol: "Pfoo", SourceFile: "internal/config/0foo.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Len(t, findings, 1)
		})

		t.Run("reports a finding with file line and check when no declared type matches", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Equal(t, []guard.Finding{{
				File:  "internal/config/loader.go",
				Line:  3,
				Check: "file-named-for-type",
			}}, findings)
		})

		t.Run("compares the base name without its extension", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "loader.go", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "loader.go", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Len(t, findings, 1)
		})

		t.Run("a file declaring only functions produces no finding even when a function matches its base name", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.FuncDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.FuncDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("a matching function satisfies a file that also declares a type", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.FuncDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 5, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Loader", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.FuncDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 5, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("a file that declares a type whose name matches no symbol produces a finding", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 5, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Unrelated", SourceFile: "internal/config/loader.go", SourceLine: 9, Kind: model.FuncDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 5, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Unrelated", SourceFile: "internal/config/loader.go", SourceLine: 9, Kind: model.FuncDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Equal(t, []guard.Finding{{
				File:  "internal/config/loader.go",
				Line:  5,
				Check: "file-named-for-type",
			}}, findings)
		})

		t.Run("a function declared before the type does not hide a mismatched type", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Load", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.FuncDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 5, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Load", SourceFile: "internal/config/loader.go", SourceLine: 3, Kind: model.FuncDeclaration},
					{FileModule: "testmod/internal/config/loader.go", Symbol: "Other", SourceFile: "internal/config/loader.go", SourceLine: 5, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Equal(t, []guard.Finding{{
				File:  "internal/config/loader.go",
				Line:  3,
				Check: "file-named-for-type",
			}}, findings)
		})
	})

	t.Run("apply Go test-file and subject-file naming conventions", func(t *testing.T) {
		t.Run("compares a Go test file base name with the _test suffix removed", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader_test.go", Symbol: "Loader", SourceFile: "internal/config/loader_test.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/loader_test.go", Symbol: "Loader", SourceFile: "internal/config/loader_test.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("reports no finding for a test file whose subject declares a matching symbol even when the test file declares only test functions", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/foo_test.go", Symbol: "TestFoo", SourceFile: "internal/config/foo_test.go", SourceLine: 7, Kind: model.FuncDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/foo_test.go", Symbol: "TestFoo", SourceFile: "internal/config/foo_test.go", SourceLine: 7, Kind: model.FuncDeclaration},
					{FileModule: "testmod/internal/config/foo.go", Symbol: "Foo", SourceFile: "internal/config/foo.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("reports no finding for a test file whose own declaration matches the subject name when no subject file is present", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/foo_test.go", Symbol: "Foo", SourceFile: "internal/config/foo_test.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/foo_test.go", Symbol: "Foo", SourceFile: "internal/config/foo_test.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})

		t.Run("reports a finding for a test file with neither a matching own declaration nor a matching subject declaration", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/bar_test.go", Symbol: "TestSomethingElse", SourceFile: "internal/config/bar_test.go", SourceLine: 7, Kind: model.FuncDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/bar_test.go", Symbol: "TestSomethingElse", SourceFile: "internal/config/bar_test.go", SourceLine: 7, Kind: model.FuncDeclaration},
					{FileModule: "testmod/internal/config/bar.go", Symbol: "Other", SourceFile: "internal/config/bar.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Equal(t, []guard.Finding{{
				File:  "internal/config/bar_test.go",
				Line:  7,
				Check: "file-named-for-type",
			}}, findings)
		})

		t.Run("matches a non-test Go file against its own declarations only", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/foo.go", Symbol: "Other", SourceFile: "internal/config/foo.go", SourceLine: 3, Kind: model.TypeDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/foo.go", Symbol: "Other", SourceFile: "internal/config/foo.go", SourceLine: 3, Kind: model.TypeDeclaration},
					{FileModule: "testmod/internal/config/foo_test.go", Symbol: "Foo", SourceFile: "internal/config/foo_test.go", SourceLine: 7, Kind: model.FuncDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Equal(t, []guard.Finding{{
				File:  "internal/config/foo.go",
				Line:  3,
				Check: "file-named-for-type",
			}}, findings)
		})

		t.Run("reports no finding for a non-test Go file that declares only unrelated helper functions", func(t *testing.T) {
			diff := model.Diff{
				AddedDeclarations: []model.Declaration{
					{FileModule: "testmod/internal/config/adapter.go", Symbol: "Load", SourceFile: "internal/config/adapter.go", SourceLine: 3, Kind: model.FuncDeclaration},
				},
			}
			head := model.Snapshot{
				Declarations: []model.Declaration{
					{FileModule: "testmod/internal/config/adapter.go", Symbol: "Load", SourceFile: "internal/config/adapter.go", SourceLine: 3, Kind: model.FuncDeclaration},
				},
			}

			findings := guard.FileNamedForType{}.Check(diff, head, config.Layers{})

			require.Empty(t, findings)
		})
	})
}