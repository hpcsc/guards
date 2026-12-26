package guard

import (
	"fmt"
	"regexp"
)

type ForbidName struct {
	Name      string
	Pattern   string
	Guideline string
}

func (f ForbidName) Check(files []string) ([]Finding, error) {
	pattern, err := regexp.Compile(f.Pattern)
	if err != nil {
		return nil, fmt.Errorf("compile pattern %q: %w", f.Pattern, err)
	}

	var findings []Finding
	for _, file := range files {
		matches, err := astGrep("$X", "identifier", file)
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			if !pattern.MatchString(match.Match) {
				continue
			}
			match.Check = f.Name
			match.Guideline = f.Guideline
			findings = append(findings, match)
		}
	}
	return findings, nil
}
