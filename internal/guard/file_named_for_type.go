package guard

import (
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
		findings = append(findings, Finding{
			File:      declarations[0].SourceFile,
			Line:      declarations[0].SourceLine,
			Check:     name,
			Guideline: f.Guideline,
		})
	}
	return findings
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
