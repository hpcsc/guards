package guard

import (
	"context"
	"fmt"
)

type ConventionChecker interface {
	Check(ctx context.Context, source Source) ([]Finding, error)
}

type ConventionConfig struct {
	Kind      string
	Name      string
	Pattern   string
	Scope     string
	Guideline string
}

var conventionsByKind = map[string]func(ConventionConfig) ConventionChecker{
	"forbid-name": func(c ConventionConfig) ConventionChecker {
		return ForbidName{
			Name:      c.Name,
			Pattern:   c.Pattern,
			Guideline: c.Guideline,
		}
	},
	"require-pattern": func(c ConventionConfig) ConventionChecker {
		return RequirePattern{
			Name:      c.Name,
			Pattern:   c.Pattern,
			Scope:     c.Scope,
			Guideline: c.Guideline,
		}
	},
}

func NewConventionChecker(convention ConventionConfig) (ConventionChecker, error) {
	factory, ok := conventionsByKind[convention.Kind]
	if !ok {
		return nil, fmt.Errorf("unknown convention kind %q", convention.Kind)
	}
	return factory(convention), nil
}
