//go:build unit

package guard_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/guards/internal/guard"
	"github.com/stretchr/testify/require"
)

func TestForbidName(t *testing.T) {
	t.Run("check", func(t *testing.T) {
		t.Run("reports a matching identifier in a changed file", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\nfunc shouldDo() {}\n"), 0o644))

			check := guard.ForbidName{
				Name:    "no-should",
				Pattern: "^(should|may|might)",
			}

			findings, err := check.Check([]string{file})
			require.NoError(t, err)
			require.Len(t, findings, 1)
			require.Equal(t, guard.Finding{
				File:  file,
				Line:  2,
				Check: "no-should",
				Match: "shouldDo",
			}, findings[0])
		})

		t.Run("reports no finding when no identifier matches", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\nfunc doThing() {}\n"), 0o644))

			check := guard.ForbidName{
				Name:    "no-should",
				Pattern: "^(should|may|might)",
			}

			findings, err := check.Check([]string{file})
			require.NoError(t, err)
			require.Empty(t, findings)
		})

		t.Run("returns an error for an invalid pattern", func(t *testing.T) {
			check := guard.ForbidName{Name: "bad", Pattern: "("}
			_, err := check.Check([]string{"x.go"})
			require.ErrorContains(t, err, "compile pattern")
		})

		t.Run("returns an error when ast-grep cannot read a file", func(t *testing.T) {
			check := guard.ForbidName{Name: "no-should", Pattern: "^should"}
			_, err := check.Check([]string{filepath.Join(t.TempDir(), "missing.go")})
			require.ErrorContains(t, err, "No such file or directory")
		})

		t.Run("returns an error when ast-grep cannot start", func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			check := guard.ForbidName{Name: "no-should", Pattern: "^should"}
			_, err := check.Check([]string{"a.go"})
			require.ErrorContains(t, err, "ast-grep")
		})

		t.Run("inspects every file in the changed set", func(t *testing.T) {
			dir := t.TempDir()
			first := filepath.Join(dir, "first.go")
			second := filepath.Join(dir, "second.go")
			require.NoError(t, os.WriteFile(first, []byte("package p\n"), 0o644))
			require.NoError(t, os.WriteFile(second, []byte("package p\nfunc mayBe() {}\n"), 0o644))

			check := guard.ForbidName{Name: "no-should", Pattern: "^(should|may|might)"}
			findings, err := check.Check([]string{first, second})
			require.NoError(t, err)
			require.Len(t, findings, 1)
			require.Equal(t, second, findings[0].File)
			require.Equal(t, "mayBe", findings[0].Match)
		})

		t.Run("carries the guideline declared on the check", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\nfunc shouldDo() {}\n"), 0o644))

			check := guard.ForbidName{
				Name:      "no-should",
				Pattern:   "^(should|may|might)",
				Guideline: "naming.md §4",
			}

			findings, err := check.Check([]string{file})
			require.NoError(t, err)
			require.Len(t, findings, 1)
			require.Equal(t, "naming.md §4", findings[0].Guideline)
		})

		t.Run("matches only identifiers rather than enclosing nodes", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\nfunc shouldDo() {}\n"), 0o644))

			check := guard.ForbidName{Name: "no-should", Pattern: "should"}
			findings, err := check.Check([]string{file})
			require.NoError(t, err)
			require.Equal(t, []guard.Finding{{
				File:  file,
				Line:  2,
				Check: "no-should",
				Match: "shouldDo",
			}}, findings)
		})

		t.Run("catches names beginning with should may or might", func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "a.go")
			require.NoError(t, os.WriteFile(file, []byte("package p\nfunc shouldDo() {}\nfunc mayBe() {}\nfunc mightWork() {}\nfunc okName() {}\n"), 0o644))

			check := guard.ForbidName{
				Name:    "no-should-may-might",
				Pattern: "^(should|may|might)",
			}

			findings, err := check.Check([]string{file})
			require.NoError(t, err)
			require.Len(t, findings, 3)
			require.Equal(t, "shouldDo", findings[0].Match)
			require.Equal(t, "mayBe", findings[1].Match)
			require.Equal(t, "mightWork", findings[2].Match)
		})
	})
}
