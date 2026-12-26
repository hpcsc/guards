package guard

import (
	"context"
	"fmt"
	"regexp"
)

var _ ConventionChecker = ForbidName{}

type ForbidName struct {
	Name      string
	Pattern   string
	Guideline string
}

func (f ForbidName) Check(ctx context.Context, source Source) ([]Finding, error) {
	pattern, err := regexp.Compile(f.Pattern)
	if err != nil {
		return nil, fmt.Errorf("compile pattern %q: %w", f.Pattern, err)
	}

	var findings []Finding
	err = astGrep(ctx, source, "$X", "identifier", func(match astGrepMatch) {
		if !pattern.MatchString(match.Match) {
			return
		}
		findings = append(findings, Finding{
			File:      match.File,
			Line:      match.Range.Start.Line + 1,
			Check:     f.Name,
			Match:     match.Match,
			Guideline: f.Guideline,
		})
	})
	if err != nil {
		return nil, err
	}
	return findings, nil
}
