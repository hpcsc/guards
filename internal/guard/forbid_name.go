package guard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
)

type ForbidName struct {
	Name      string
	Pattern   string
	Guideline string
}

type astGrepMatch struct {
	Match string `json:"text"`
	Range struct {
		Start struct {
			Line int `json:"line"`
		} `json:"start"`
	} `json:"range"`
}

func (f ForbidName) Check(files []string) ([]Finding, error) {
	pattern, err := regexp.Compile(f.Pattern)
	if err != nil {
		return nil, fmt.Errorf("compile pattern %q: %w", f.Pattern, err)
	}

	var findings []Finding
	for _, file := range files {
		matches, err := f.matches(file)
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			if !pattern.MatchString(match.Match) {
				continue
			}
			match.Check = f.Name
			findings = append(findings, match)
		}
	}
	return findings, nil
}

func (f ForbidName) matches(file string) ([]Finding, error) {
	cmd := exec.Command("ast-grep", "run", "--pattern", "$X", "--selector", "identifier", "--lang", "go", "--json", file)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) == 0 {
			if bytes.Equal(bytes.TrimSpace(out), []byte("[]")) {
				return nil, nil
			}
		}
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("ast-grep %s: %s", file, exitErr.Stderr)
		}
		return nil, fmt.Errorf("ast-grep %s: %w", file, err)
	}

	var matches []astGrepMatch
	if err := json.Unmarshal(out, &matches); err != nil {
		return nil, fmt.Errorf("parse ast-grep output for %s: %w", file, err)
	}

	findings := make([]Finding, 0, len(matches))
	for _, match := range matches {
		findings = append(findings, Finding{
			File:  file,
			Line:  match.Range.Start.Line + 1,
			Match: match.Match,
		})
	}
	return findings, nil
}
