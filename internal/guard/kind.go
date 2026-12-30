package guard

type Kind struct {
	Name   string
	Engine string
}

func BuiltInKinds() []Kind {
	return []Kind{
		{Name: "no-import-up", Engine: "adapter"},
		{Name: "file-named-for-type", Engine: "adapter"},
		{Name: "forbid-name", Engine: "ast-grep"},
		{Name: "require-pattern", Engine: "ast-grep"},
	}
}
