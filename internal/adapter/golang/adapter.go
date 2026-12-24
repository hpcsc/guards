package golang

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/model"
	"golang.org/x/tools/go/packages"
)

type Adapter struct {
	dir string
}

func New(dir string) *Adapter {
	return &Adapter{dir: dir}
}

func (a *Adapter) Model(layers config.Layers) (model.Model, error) {
	return modelAt(a.dir, layers)
}

func (a *Adapter) ModelAt(ref string, layers config.Layers) (model.Model, error) {
	workDir, err := os.MkdirTemp("", "guards-checkout-*")
	if err != nil {
		return model.Model{}, fmt.Errorf("create checkout dir: %w", err)
	}
	defer os.RemoveAll(workDir)

	cmd := exec.Command("git", "-C", a.dir, "worktree", "add", "--detach", workDir, ref)
	if out, err := cmd.CombinedOutput(); err != nil {
		return model.Model{}, fmt.Errorf("checkout %s: %s: %w", ref, string(out), err)
	}
	defer func() {
		exec.Command("git", "-C", a.dir, "worktree", "remove", "--force", workDir).Run()
	}()

	return modelAt(workDir, layers)
}

func modelAt(dir string, layers config.Layers) (model.Model, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedSyntax | packages.NeedModule,
		Dir:  dir,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return model.Model{}, fmt.Errorf("load packages in %s: %w", dir, err)
	}
	if n := packages.PrintErrors(pkgs); n > 0 {
		return model.Model{}, fmt.Errorf("package errors in %s", dir)
	}

	modulePath := modulePath(pkgs)
	m := model.Model{}
	for _, pkg := range pkgs {
		pkgImportPath := pkg.PkgPath
		m.Modules = append(m.Modules, model.Module{
			ID:    pkgImportPath,
			Layer: moduleLayer(pkg, layers),
		})

		for _, imp := range pkg.Imports {
			impPath := imp.PkgPath
			if !importedBySameModule(impPath, modulePath) {
				continue
			}
			file, line := importSource(pkg, impPath)
			if file != "" && modulePath != "" {
				file = strings.TrimPrefix(file, dir+"/")
			}
			m.Depends = append(m.Depends, model.Depends{
				From:       pkgImportPath,
				To:         impPath,
				SourceFile: file,
				SourceLine: line,
			})
		}
	}

	return m, nil
}

func modulePath(pkgs []*packages.Package) string {
	for _, pkg := range pkgs {
		if pkg.Module != nil {
			return pkg.Module.Path
		}
	}
	return ""
}

func moduleLayer(pkg *packages.Package, layers config.Layers) string {
	if pkg.Module == nil {
		return ""
	}
	pkgPath := pkg.PkgPath
	if !strings.HasPrefix(pkgPath, pkg.Module.Path) {
		return ""
	}
	rel := strings.TrimPrefix(pkgPath, pkg.Module.Path+"/")
	layer, _ := layers.LayerFor(rel)
	return layer
}

func importedBySameModule(importPath, modulePath string) bool {
	return modulePath != "" && (importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/"))
}

func importSource(pkg *packages.Package, targetPath string) (string, int) {
	for i, f := range pkg.Syntax {
		for _, spec := range f.Imports {
			if unquote(spec.Path.Value) != targetPath {
				continue
			}
			var file string
			if i < len(pkg.GoFiles) {
				file = pkg.GoFiles[i]
			}
			return file, pkg.Fset.Position(spec.Pos()).Line
		}
	}
	return "", 0
}

func unquote(s string) string {
	q, err := strconv.Unquote(s)
	if err != nil {
		return s
	}
	return q
}
