package guard

import (
	"path/filepath"
	"strings"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/model"
)

type FileNamedForType struct {
	Name      string
	Guideline string
}

func (f FileNamedForType) Check(diff model.Diff, head model.Snapshot, _ config.Layers) []Finding {
	name := f.Name
	if name == "" {
		name = "file-named-for-type"
	}

	changed := changedFileModules(diff)
	var findings []Finding
	for _, fileModule := range changed {
		declarations := declarationsInModule(head, fileModule)
		if len(declarations) == 0 {
			continue
		}
		sourceFile := declarations[0].SourceFile
		testFile := isGoTestFile(sourceFile)
		if !testFile && !declaresType(declarations) {
			continue
		}
		base := comparisonBase(sourceFile)
		candidates := declarations
		if testFile {
			candidates = append(candidates, declarationsInSourceFile(head, subjectFile(sourceFile))...)
		}
		if matchesAnySymbol(base, candidates) {
			continue
		}
		findings = append(findings, Finding{
			File:      sourceFile,
			Line:      declarations[0].SourceLine,
			Check:     name,
			Guideline: f.Guideline,
		})
	}
	return findings
}

func declaresType(declarations []model.Declaration) bool {
	for _, d := range declarations {
		if d.Kind == model.TypeDeclaration {
			return true
		}
	}
	return false
}

func changedFileModules(diff model.Diff) []string {
	seen := make(map[string]bool)
	var modules []string
	for _, d := range diff.AddedDeclarations {
		if seen[d.FileModule] {
			continue
		}
		seen[d.FileModule] = true
		modules = append(modules, d.FileModule)
	}
	for _, d := range diff.RemovedDeclarations {
		if seen[d.FileModule] {
			continue
		}
		seen[d.FileModule] = true
		modules = append(modules, d.FileModule)
	}
	return modules
}

func declarationsInModule(head model.Snapshot, fileModule string) []model.Declaration {
	var declarations []model.Declaration
	for _, d := range head.Declarations {
		if d.FileModule == fileModule {
			declarations = append(declarations, d)
		}
	}
	return declarations
}

func declarationsInSourceFile(head model.Snapshot, sourceFile string) []model.Declaration {
	var declarations []model.Declaration
	for _, d := range head.Declarations {
		if d.SourceFile == sourceFile {
			declarations = append(declarations, d)
		}
	}
	return declarations
}

func baseName(sourceFile string) string {
	name := filepath.Base(sourceFile)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func comparisonBase(sourceFile string) string {
	base := baseName(sourceFile)
	if isGoTestFile(sourceFile) {
		return strings.TrimSuffix(base, "_test")
	}
	return base
}

func isGoTestFile(sourceFile string) bool {
	return strings.HasSuffix(sourceFile, "_test.go")
}

func subjectFile(testSourceFile string) string {
	return strings.TrimSuffix(testSourceFile, "_test.go") + ".go"
}

func matchesAnySymbol(base string, declarations []model.Declaration) bool {
	for _, d := range declarations {
		if namesMatch(base, d.Symbol) {
			return true
		}
	}
	return false
}

func namesMatch(base, symbol string) bool {
	return normalizeName(base) == normalizeName(symbol)
}

func normalizeName(name string) string {
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '_' {
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}
