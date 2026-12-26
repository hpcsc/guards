package guard

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

var _ ConventionChecker = RequirePattern{}

type RequirePattern struct {
	Name      string
	Pattern   string
	Scope     string
	Guideline string
}

func (r RequirePattern) Check(ctx context.Context, source Source) ([]Finding, error) {
	var inScope []string
	for _, file := range source.Files {
		if !strings.HasSuffix(file, ".go") {
			continue
		}
		ok, err := r.matchScope(file)
		if err != nil {
			return nil, fmt.Errorf("match scope %q: %w", r.Scope, err)
		}
		if ok {
			inScope = append(inScope, file)
		}
	}
	if len(inScope) == 0 {
		return nil, nil
	}

	matched := make(map[string]bool)
	err := astGrep(ctx, Source{Dir: source.Dir, Files: inScope}, r.Pattern, "", func(match astGrepMatch) {
		matched[match.File] = true
	})
	if err != nil {
		return nil, err
	}

	var findings []Finding
	for _, file := range inScope {
		if matched[file] {
			continue
		}
		findings = append(findings, Finding{
			File:      file,
			Check:     r.Name,
			Pattern:   r.Pattern,
			Guideline: r.Guideline,
		})
	}
	return findings, nil
}

func (r RequirePattern) matchScope(file string) (bool, error) {
	if strings.Contains(r.Scope, "/") {
		return filepath.Match(r.Scope, filepath.ToSlash(file))
	}
	return filepath.Match(r.Scope, filepath.Base(file))
}
