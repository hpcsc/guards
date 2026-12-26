package model

import "slices"

type Module struct {
	ID    string
	Layer string
}

type Dep struct {
	From       string
	To         string
	SourceFile string
	SourceLine int
}

type Declaration struct {
	Module string
	Symbol string
	File   string
	Line   int
}

type Diff struct {
	AddedDeps           []Dep
	AddedDeclarations   []Declaration
	RemovedDeclarations []Declaration
}

type Snapshot struct {
	Modules      []Module
	Deps         []Dep
	Declarations []Declaration
}

func (head Snapshot) AddedDeps(base Snapshot) []Dep {
	if len(base.Deps) == 0 {
		return head.Deps
	}
	if len(head.Deps) == 0 {
		return nil
	}

	inBase := make(map[depKey]bool, len(base.Deps))
	for _, d := range base.Deps {
		inBase[depKey{d.From, d.To}] = true
	}

	var added []Dep
	for _, d := range head.Deps {
		if !inBase[depKey{d.From, d.To}] {
			added = append(added, d)
		}
	}
	return added
}

type depKey struct {
	from string
	to   string
}

func (head Snapshot) AddedDeclarations(base Snapshot) []Declaration {
	inBase := make(map[declarationKey]bool, len(base.Declarations))
	for _, d := range base.Declarations {
		inBase[declarationKey{d.Module, d.Symbol}] = true
	}

	var added []Declaration
	for _, d := range head.Declarations {
		if !inBase[declarationKey{d.Module, d.Symbol}] {
			added = append(added, d)
		}
	}
	return added
}

func (base Snapshot) RemovedDeclarations(head Snapshot) []Declaration {
	inHead := make(map[declarationKey]bool, len(head.Declarations))
	for _, d := range head.Declarations {
		inHead[declarationKey{d.Module, d.Symbol}] = true
	}

	var removed []Declaration
	for _, d := range base.Declarations {
		if !inHead[declarationKey{d.Module, d.Symbol}] {
			removed = append(removed, d)
		}
	}
	return removed
}

func (diff Diff) ChangedDeclarationModules() []string {
	seen := make(map[string]bool)
	var modules []string
	for _, d := range diff.AddedDeclarations {
		if !seen[d.Module] {
			seen[d.Module] = true
			modules = append(modules, d.Module)
		}
	}
	for _, d := range diff.RemovedDeclarations {
		if !seen[d.Module] {
			seen[d.Module] = true
			modules = append(modules, d.Module)
		}
	}
	slices.Sort(modules)
	return modules
}

type declarationKey struct {
	module string
	symbol string
}
