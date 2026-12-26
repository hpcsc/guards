//go:build unit

package guard_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/guards/internal/guard"
	"github.com/stretchr/testify/require"
)

func TestRequirePattern(t *testing.T) {
	t.Run("check", func(t *testing.T) {
		t.Run("reports a finding when a file in scope lacks the required pattern", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a_test.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\n"), 0o644))

			check := guard.RequirePattern{
				Name:    "unit-build-tag",
				Pattern: "//go:build unit",
				Scope:   "*_test.go",
			}

			findings, err := check.Check(context.Background(), guard.Source{Files: []string{file}})
			require.NoError(t, err)
			require.Equal(t, []guard.Finding{{
				File:    file,
				Check:   "unit-build-tag",
				Pattern: "//go:build unit",
			}}, findings)
		})

		t.Run("carries the guideline declared on the check", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a_test.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\n"), 0o644))

			check := guard.RequirePattern{
				Name:      "unit-build-tag",
				Pattern:   "//go:build unit",
				Scope:     "*_test.go",
				Guideline: "go/testing-patterns.md",
			}

			findings, err := check.Check(context.Background(), guard.Source{Files: []string{file}})
			require.NoError(t, err)
			require.Len(t, findings, 1)
			require.Equal(t, "go/testing-patterns.md", findings[0].Guideline)
		})

		t.Run("reports no finding when a file in scope contains the required pattern", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a_test.go")
			require.NoError(t, os.WriteFile(file, []byte("//go:build unit\n\npackage p\n"), 0o644))

			check := guard.RequirePattern{
				Name:    "unit-build-tag",
				Pattern: "//go:build unit",
				Scope:   "*_test.go",
			}

			findings, err := check.Check(context.Background(), guard.Source{Files: []string{file}})
			require.NoError(t, err)
			require.Empty(t, findings)
		})

		t.Run("ignores a changed file outside the scope glob", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\n"), 0o644))

			check := guard.RequirePattern{
				Name:    "unit-build-tag",
				Pattern: "//go:build unit",
				Scope:   "*_test.go",
			}

			findings, err := check.Check(context.Background(), guard.Source{Files: []string{file}})
			require.NoError(t, err)
			require.Empty(t, findings)
		})

		t.Run("checks every in-scope file in the changed set", func(t *testing.T) {
			dir := t.TempDir()
			outOfScope := filepath.Join(dir, "a.go")
			tagged := filepath.Join(dir, "b_test.go")
			untagged := filepath.Join(dir, "c_test.go")
			require.NoError(t, os.WriteFile(outOfScope, []byte("package p\n"), 0o644))
			require.NoError(t, os.WriteFile(tagged, []byte("//go:build unit\n\npackage p\n"), 0o644))
			require.NoError(t, os.WriteFile(untagged, []byte("package p\n"), 0o644))

			check := guard.RequirePattern{
				Name:    "unit-build-tag",
				Pattern: "//go:build unit",
				Scope:   "*_test.go",
			}

			findings, err := check.Check(context.Background(), guard.Source{Files: []string{outOfScope, tagged, untagged}})
			require.NoError(t, err)
			require.Equal(t, []guard.Finding{{
				File:    untagged,
				Check:   "unit-build-tag",
				Pattern: "//go:build unit",
			}}, findings)
		})

		t.Run("matches a path-qualified scope against the relative file path", func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "internal"), 0o755))
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "other"), 0o755))
			outside := "other/a_test.go"
			inside := "internal/a_test.go"
			require.NoError(t, os.WriteFile(filepath.Join(dir, outside), []byte("package p\n"), 0o644))
			require.NoError(t, os.WriteFile(filepath.Join(dir, inside), []byte("package p\n"), 0o644))

			check := guard.RequirePattern{
				Name:    "unit-build-tag",
				Pattern: "//go:build unit",
				Scope:   "internal/*_test.go",
			}

			findings, err := check.Check(context.Background(), guard.Source{
				Dir:   dir,
				Files: []string{outside, inside},
			})
			require.NoError(t, err)
			require.Equal(t, []guard.Finding{{
				File:    inside,
				Check:   "unit-build-tag",
				Pattern: "//go:build unit",
			}}, findings)
		})

		t.Run("recognizes the required pattern when a path-qualified scope matches", func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "internal"), 0o755))
			file := "internal/a_test.go"
			require.NoError(t, os.WriteFile(filepath.Join(dir, file), []byte("//go:build unit\n\npackage p\n"), 0o644))

			check := guard.RequirePattern{
				Name:    "unit-build-tag",
				Pattern: "//go:build unit",
				Scope:   "internal/*_test.go",
			}

			findings, err := check.Check(context.Background(), guard.Source{Dir: dir, Files: []string{file}})
			require.NoError(t, err)
			require.Empty(t, findings)
		})

		t.Run("returns an error for an invalid scope glob", func(t *testing.T) {
			check := guard.RequirePattern{
				Name:    "bad-scope",
				Pattern: "//go:build unit",
				Scope:   "[",
			}
			_, err := check.Check(context.Background(), guard.Source{Files: []string{"a_test.go"}})
			require.ErrorContains(t, err, "match scope")
		})

		t.Run("returns an error when ast-grep cannot read a file", func(t *testing.T) {
			check := guard.RequirePattern{
				Name:    "unit-build-tag",
				Pattern: "//go:build unit",
				Scope:   "*_test.go",
			}
			_, err := check.Check(context.Background(), guard.Source{Files: []string{filepath.Join(t.TempDir(), "missing_test.go")}})
			require.ErrorContains(t, err, "No such file or directory")
		})
	})
}
