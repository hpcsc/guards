package model

type Module struct {
	ID    string
	Layer string
}

type Depends struct {
	From       string
	To         string
	SourceFile string
	SourceLine int
}

type Model struct {
	Modules []Module
	Depends []Depends
}

func (head Model) AddedDepends(base Model) []Depends {
	if len(base.Depends) == 0 {
		return head.Depends
	}
	if len(head.Depends) == 0 {
		return nil
	}

	inBase := make(map[dependsKey]bool, len(base.Depends))
	for _, d := range base.Depends {
		inBase[dependsKey{d.From, d.To}] = true
	}

	var added []Depends
	for _, d := range head.Depends {
		if !inBase[dependsKey{d.From, d.To}] {
			added = append(added, d)
		}
	}
	return added
}

type dependsKey struct {
	from string
	to   string
}
