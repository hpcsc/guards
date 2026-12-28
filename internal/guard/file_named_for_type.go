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

	byModule := make(map[string][]model.Declaration, len(head.Declarations))
	bySourceFile := make(map[string][]model.Declaration, len(head.Declarations))
	for _, d := range head.Declarations {
		byModule[d.FileModule] = append(byModule[d.FileModule], d)
		bySourceFile[d.SourceFile] = append(bySourceFile[d.SourceFile], d)
	}

	var findings []Finding
	for _, fileModule := range diff.ChangedDeclarationModules() {
		declarations := byModule[fileModule]
		if len(declarations) == 0 {
			continue
		}
		sourceFile := declarations[0].SourceFile
		testFile := f.isGoTestFile(sourceFile)
		if !testFile && !f.declaresType(declarations) {
			continue
		}
		base := f.normalizeName(f.comparisonBase(sourceFile))
		candidates := declarations
		if testFile {
			candidates = append(candidates, bySourceFile[f.subjectFile(sourceFile)]...)
		}
		if f.matchesAnySymbol(base, candidates) {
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

func (f FileNamedForType) declaresType(declarations []model.Declaration) bool {
	for _, d := range declarations {
		if d.Kind == model.TypeDeclaration {
			return true
		}
	}
	return false
}

func (f FileNamedForType) baseName(sourceFile string) string {
	name := filepath.Base(sourceFile)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func (f FileNamedForType) comparisonBase(sourceFile string) string {
	base := f.baseName(sourceFile)
	if f.isGoTestFile(sourceFile) {
		return strings.TrimSuffix(base, "_test")
	}
	return base
}

func (f FileNamedForType) isGoTestFile(sourceFile string) bool {
	return strings.HasSuffix(sourceFile, "_test.go")
}

func (f FileNamedForType) subjectFile(testSourceFile string) string {
	return strings.TrimSuffix(testSourceFile, "_test.go") + ".go"
}

func (f FileNamedForType) matchesAnySymbol(base string, declarations []model.Declaration) bool {
	for _, d := range declarations {
		if base == f.normalizeName(d.Symbol) {
			return true
		}
	}
	return false
}

func (f FileNamedForType) normalizeName(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), "_", "")
}
