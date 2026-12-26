package guard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
)

type astGrepMatch struct {
	Match string `json:"text"`
	Range struct {
		Start struct {
			Line int `json:"line"`
		} `json:"start"`
	} `json:"range"`
}

func astGrep(pattern, selector, file string) ([]Finding, error) {
	args := []string{"run", "--pattern", pattern, "--lang", "go", "--json"}
	if selector != "" {
		args = append(args, "--selector", selector)
	}
	args = append(args, file)

	out, err := exec.Command("ast-grep", args...).Output()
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
