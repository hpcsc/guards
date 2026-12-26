package guard

import (
	"fmt"
	"path/filepath"
)

type RequirePattern struct {
	Name      string
	Pattern   string
	Scope     string
	Guideline string
}

func (r RequirePattern) Check(files []string) ([]Finding, error) {
	var findings []Finding
	for _, file := range files {
		inScope, err := filepath.Match(r.Scope, filepath.Base(file))
		if err != nil {
			return nil, fmt.Errorf("match scope %q: %w", r.Scope, err)
		}
		if !inScope {
			continue
		}
		matches, err := astGrep(r.Pattern, "", file)
		if err != nil {
			return nil, err
		}
		if len(matches) == 0 {
			findings = append(findings, Finding{
				File:      file,
				Check:     r.Name,
				Pattern:   r.Pattern,
				Guideline: r.Guideline,
			})
		}
	}
	return findings, nil
}
