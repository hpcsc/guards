//go:build unit

package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hpcsc/guards/internal/adapter/golang"
	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/model"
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
			require.Len(t, m.Modules, 6)
			for _, mod := range m.Modules {
				require.False(t, strings.HasSuffix(mod.ID, ".test"))
			}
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

		t.Run("test files do not duplicate dependency facts and source positions are module-relative", func(t *testing.T) {
			adapter := golang.New(moduleDir(t))

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			require.Equal(t, []model.Dep{
				{From: "testmod/pkg/a", To: "testmod/pkg/b", SourceFile: "pkg/a/a.go", SourceLine: 6},
				{From: "testmod/pkg/a", To: "testmod/pkg/c", SourceFile: "pkg/a/a.go", SourceLine: 7},
				{From: "testmod/pkg/a", To: "testmod/pkg/d", SourceFile: "pkg/a/other.go", SourceLine: 3},
			}, m.Deps)
		})
	})

	t.Run("declarations", func(t *testing.T) {
		t.Run("a package yields one symbol entry for each declared type and function", func(t *testing.T) {
			adapter := golang.New(moduleDir(t))

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a/a.go", Symbol: "A", SourceFile: "pkg/a/a.go", SourceLine: 11, Kind: model.TypeDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a/a.go", Symbol: "Alias", SourceFile: "pkg/a/a.go", SourceLine: 12, Kind: model.TypeDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a/a.go", Symbol: "F", SourceFile: "pkg/a/a.go", SourceLine: 19, Kind: model.FuncDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a/other.go", Symbol: "Other", SourceFile: "pkg/a/other.go", SourceLine: 5, Kind: model.TypeDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a/other.go", Symbol: "UseOther", SourceFile: "pkg/a/other.go", SourceLine: 7, Kind: model.FuncDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/b/b.go", Symbol: "G", SourceFile: "pkg/b/b.go", SourceLine: 3, Kind: model.FuncDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/c/c.go", Symbol: "D", SourceFile: "pkg/c/c.go", SourceLine: 3, Kind: model.FuncDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/d/d.go", Symbol: "E", SourceFile: "pkg/d/d.go", SourceLine: 3, Kind: model.FuncDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/unmapped/unmapped.go", Symbol: "H", SourceFile: "pkg/unmapped/unmapped.go", SourceLine: 5, Kind: model.FuncDeclaration,
			})
			for _, d := range m.Declarations {
				require.NotEqual(t, "Method", d.Symbol)
				require.NotEqual(t, "ConstVal", d.Symbol)
				require.NotEqual(t, "VarVal", d.Symbol)
			}
		})

		t.Run("test files contribute their declarations without duplicating ordinary files", func(t *testing.T) {
			adapter := golang.New(moduleDir(t))

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a/a_test.go", Symbol: "aTester", SourceFile: "pkg/a/a_test.go", SourceLine: 9, Kind: model.TypeDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a/a_test.go", Symbol: "TestF", SourceFile: "pkg/a/a_test.go", SourceLine: 11, Kind: model.FuncDeclaration,
			})
			require.Contains(t, m.Declarations, model.Declaration{
				FileModule: "testmod/pkg/a_test/external_test.go", Symbol: "ExternalHelper", SourceFile: "pkg/a/external_test.go", SourceLine: 3, Kind: model.TypeDeclaration,
			})
			count := 0
			for _, d := range m.Declarations {
				if d.Symbol == "A" {
					count++
				}
			}
			require.Equal(t, 1, count)
		})

		t.Run("two files in one package produce distinct file modules", func(t *testing.T) {
			adapter := golang.New(moduleDir(t))

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			moduleFor := func(symbol string) string {
				for _, d := range m.Declarations {
					if d.Symbol == symbol {
						return d.FileModule
					}
				}
				return ""
			}
			require.Equal(t, "testmod/pkg/a/a.go", moduleFor("A"))
			require.Equal(t, "testmod/pkg/a/other.go", moduleFor("Other"))
			require.NotEqual(t, moduleFor("A"), moduleFor("Other"))
		})

		t.Run("declaration file modules do not collide with package module ids", func(t *testing.T) {
			adapter := golang.New(moduleDir(t))

			m, err := adapter.Snapshot(emptyLayers(t))
			require.NoError(t, err)

			packageIDs := make(map[string]bool)
			for _, mod := range m.Modules {
				packageIDs[mod.ID] = true
			}
			for _, d := range m.Declarations {
				require.False(t, packageIDs[d.FileModule], "declaration file module %q collides with a package module id", d.FileModule)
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
	"testmod/pkg/c"
)

type (
	A     struct{}
	Alias int
)

const ConstVal = 1

var VarVal = 2

func F() {
	fmt.Println(b.G(), c.D())
}

func (a A) Method() {}
`)
	writeFile(t, tmp, "pkg/a/other.go", `package a

import "testmod/pkg/d"

type Other struct{}

func UseOther() {
	d.E()
}
`)
	writeFile(t, tmp, "pkg/a/a_test.go", `package a

import (
	"testing"

	"testmod/pkg/b"
)

type aTester struct{}

func TestF(t *testing.T) {
	b.G()
}
`)
	writeFile(t, tmp, "pkg/a/external_test.go", `package a_test

type ExternalHelper struct{}
`)
	writeFile(t, tmp, "pkg/b/b.go", `package b

func G() string {
	return "b"
}
`)
	writeFile(t, tmp, "pkg/c/c.go", `package c

func D() string {
	return "d"
}
`)
	writeFile(t, tmp, "pkg/d/d.go", `package d

func E() string {
	return "e"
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
