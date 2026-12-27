package golang

import (
	"fmt"
	"go/ast"
	"os"
	"os/exec"
	"path/filepath"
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

func (a *Adapter) Snapshot(layers config.Layers) (model.Snapshot, error) {
	return snapshotAt(a.dir, layers)
}

func (a *Adapter) SnapshotAt(ref string, layers config.Layers) (model.Snapshot, error) {
	workDir, err := os.MkdirTemp("", "guards-checkout-*")
	if err != nil {
		return model.Snapshot{}, fmt.Errorf("create checkout dir: %w", err)
	}
	defer os.RemoveAll(workDir)

	cmd := exec.Command("git", "-C", a.dir, "worktree", "add", "--detach", workDir, ref)
	if out, err := cmd.CombinedOutput(); err != nil {
		return model.Snapshot{}, fmt.Errorf("checkout %s: %s: %w", ref, string(out), err)
	}
	defer func() {
		exec.Command("git", "-C", a.dir, "worktree", "remove", "--force", workDir).Run()
	}()

	return snapshotAt(workDir, layers)
}

func snapshotAt(dir string, layers config.Layers) (model.Snapshot, error) {
	cfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedSyntax | packages.NeedModule,
		Dir:   dir,
		Tests: true,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return model.Snapshot{}, fmt.Errorf("load packages in %s: %w", dir, err)
	}
	if n := packages.PrintErrors(pkgs); n > 0 {
		return model.Snapshot{}, fmt.Errorf("package errors in %s", dir)
	}

	modulePath := modulePath(pkgs)
	m := model.Snapshot{}
	seenModules := make(map[string]bool)
	seenFiles := make(map[string]bool)
	seenDeps := make(map[string]bool)
	for _, pkg := range pkgs {
		if strings.HasSuffix(pkg.ID, ".test") || pkg.ForTest != "" {
			continue
		}
		pkgImportPath := pkg.PkgPath
		if !seenModules[pkgImportPath] {
			seenModules[pkgImportPath] = true
			m.Modules = append(m.Modules, model.Module{
				ID:    pkgImportPath,
				Layer: moduleLayer(pkg, layers),
			})
		}

		unique := uniqueSyntax(pkg, seenFiles)
		m.Declarations = append(m.Declarations, declarations(unique, dir)...)

		for _, f := range unique.Syntax {
			file := strings.TrimPrefix(pkg.Fset.Position(f.Package).Filename, dir+"/")
			for _, spec := range f.Imports {
				impPath := unquote(spec.Path.Value)
				if !importedBySameModule(impPath, modulePath) {
					continue
				}
				key := pkgImportPath + "\x00" + impPath
				if seenDeps[key] {
					continue
				}
				seenDeps[key] = true
				m.Deps = append(m.Deps, model.Dep{
					From:       pkgImportPath,
					To:         impPath,
					SourceFile: file,
					SourceLine: pkg.Fset.Position(spec.Pos()).Line,
				})
			}
		}
	}

	return m, nil
}

func uniqueSyntax(pkg *packages.Package, seen map[string]bool) *packages.Package {
	unique := *pkg
	unique.Syntax = nil
	for _, f := range pkg.Syntax {
		file := pkg.Fset.Position(f.Package).Filename
		if seen[file] {
			continue
		}
		seen[file] = true
		unique.Syntax = append(unique.Syntax, f)
	}
	return &unique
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

func declarations(pkg *packages.Package, dir string) []model.Declaration {
	var result []model.Declaration
	for _, f := range pkg.Syntax {
		file := strings.TrimPrefix(pkg.Fset.Position(f.Package).Filename, dir+"/")
		fileModule := pkg.PkgPath + "/" + filepath.Base(file)
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok {
						result = append(result, model.Declaration{
							FileModule: fileModule,
							Symbol:     ts.Name.Name,
							SourceFile: file,
							SourceLine: pkg.Fset.Position(ts.Name.Pos()).Line,
							Kind:       model.TypeDeclaration,
						})
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil {
					result = append(result, model.Declaration{
						FileModule: fileModule,
						Symbol:     d.Name.Name,
						SourceFile: file,
						SourceLine: pkg.Fset.Position(d.Name.Pos()).Line,
						Kind:       model.FuncDeclaration,
					})
				}
			}
		}
	}
	return result
}

func unquote(s string) string {
	q, err := strconv.Unquote(s)
	if err != nil {
		return s
	}
	return q
}
