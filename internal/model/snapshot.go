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
	FileModule string
	Symbol     string
	SourceFile string
	SourceLine int
}

type Snapshot struct {
	Modules      []Module
	Deps         []Dep
	Declarations []Declaration
}
