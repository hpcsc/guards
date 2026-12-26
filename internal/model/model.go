package model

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
