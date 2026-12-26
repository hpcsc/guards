//go:build unit

package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/hpcsc/guards/internal/adapter/golang"
	"github.com/hpcsc/guards/internal/config"
	"github.com/stretchr/testify/require"
)

func TestAdapter(t *testing.T) {
	t.Run("load", func(t *testing.T) {
		t.Run("loading a directory produces one module fact per package", func(t *testing.T) {
			dir := moduleDir(t)
			adapter := golang.New(dir)

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			ids := make(map[string]bool)
			for _, mod := range m.Modules {
				ids[mod.ID] = true
			}
			require.True(t, ids["testmod/pkg/a"])
			require.True(t, ids["testmod/pkg/b"])
			require.True(t, ids["testmod/pkg/unmapped"])
		})

		t.Run("a package whose path matches a layer glob carries that layer", func(t *testing.T) {
			dir := moduleDir(t)
			adapter := golang.New(dir)

			layers := config.Layers{
				Order: []string{"testlayer"},
				Map:   map[string][]string{"testlayer": {"pkg/a/", "pkg/b/"}},
			}

			m, err := adapter.Snapshot(layers)
			require.NoError(t, err)

			for _, mod := range m.Modules {
				switch mod.ID {
				case "testmod/pkg/a":
					require.Equal(t, "testlayer", mod.Layer)
				case "testmod/pkg/b":
					require.Equal(t, "testlayer", mod.Layer)
				}
			}
		})

		t.Run("a package whose path matches no layer carries no layer", func(t *testing.T) {
			dir := moduleDir(t)
			adapter := golang.New(dir)

			layers := config.Layers{
				Order: []string{"testlayer"},
				Map:   map[string][]string{"testlayer": {"pkg/a/"}},
			}

			m, err := adapter.Snapshot(layers)
			require.NoError(t, err)

			for _, mod := range m.Modules {
				if mod.ID == "testmod/pkg/unmapped" {
					require.Empty(t, mod.Layer)
				}
			}
		})
	})

	t.Run("imports", func(t *testing.T) {
		t.Run("an import of another package in the same module produces a depends fact", func(t *testing.T) {
			dir := moduleDir(t)
			adapter := golang.New(dir)

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			var found bool
			for _, d := range m.Deps {
				if d.From == "testmod/pkg/a" && d.To == "testmod/pkg/b" {
					found = true
					require.NotEmpty(t, d.SourceFile)
					require.Positive(t, d.SourceLine)
				}
			}
			require.True(t, found, "expected dep fact from pkg/a to pkg/b")
		})

		t.Run("an import of a package outside the module produces no dep fact", func(t *testing.T) {
			dir := moduleDir(t)
			adapter := golang.New(dir)

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			for _, d := range m.Deps {
				require.NotEqual(t, "fmt", d.To)
				require.NotEqual(t, "fmt", d.From)
			}
		})

		t.Run("a package with no imports produces no dep facts", func(t *testing.T) {
			dir := moduleDir(t)
			adapter := golang.New(dir)

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			for _, d := range m.Deps {
				require.NotEqual(t, "testmod/pkg/unmapped", d.From)
			}
		})
	})

	t.Run("snapshot at ref", func(t *testing.T) {
		t.Run("building at a ref returns the snapshot of that ref's tree", func(t *testing.T) {
			dir := repoDir(t)
			adapter := golang.New(dir)

			first, err := adapter.SnapshotAt("HEAD~1", emptyLayers(t))
			require.NoError(t, err)
			require.NotEmpty(t, first.Modules)
			require.Empty(t, first.Deps)
		})

		t.Run("building defaults to the working tree when no ref is given", func(t *testing.T) {
			dir := moduleDir(t)
			adapter := golang.New(dir)

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)
			require.NotEmpty(t, m.Modules)
		})
	})
}

func moduleDir(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()

	writeFile(t, tmp, "go.mod", "module testmod\n\ngo 1.27\n")
	writeFile(t, tmp, "pkg/a/a.go", `package a

import (
	"fmt"

	"testmod/pkg/b"
)

func F() {
	fmt.Println(b.G())
}
`)
	writeFile(t, tmp, "pkg/b/b.go", `package b

func G() string {
	return "b"
}
`)
	writeFile(t, tmp, "pkg/unmapped/unmapped.go", `package unmapped

import "fmt"

func H() {
	fmt.Println("unmapped")
}
`)

	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = tmp
	_ = cmd.Run()

	return tmp
}

func repoDir(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()

	execCmd(t, tmp, "git", "init")
	execCmd(t, tmp, "git", "config", "user.email", "test@test")
	execCmd(t, tmp, "git", "config", "user.name", "test")
	execCmd(t, tmp, "git", "config", "commit.gpgSign", "false")
	execCmd(t, tmp, "git", "config", "tag.gpgSign", "false")

	writeFile(t, tmp, "go.mod", "module testmod\n\ngo 1.27\n")
	writeFile(t, tmp, "pkg/a/a.go", `package a

func F() string {
	return "a"
}
`)

	execCmd(t, tmp, "git", "add", "go.mod", "pkg/a/a.go")
	execCmd(t, tmp, "git", "commit", "-m", "first")

	writeFile(t, tmp, "pkg/a/a.go", `package a

import "testmod/pkg/b"

func F() string {
	return b.G()
}
`)
	writeFile(t, tmp, "pkg/b/b.go", `package b

func G() string {
	return "b"
}
`)

	execCmd(t, tmp, "go", "mod", "tidy")
	runCmd(t, tmp, "git", "add", "go.mod", "pkg/a/a.go", "pkg/b/b.go")
	runCmd(t, tmp, "git", "commit", "-m", "second")

	return tmp
}

func writeFile(t *testing.T, dir, path, content string) {
	t.Helper()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func execCmd(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %s: %v", name, args, string(out), err)
	}
}

func runCmd(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	_ = cmd.Run()
}

func emptyLayers(t *testing.T) config.Layers {
	t.Helper()
	return config.Layers{
		Order: []string{"empty"},
		Map:   map[string][]string{"empty": {"no-match/"}},
	}
}
