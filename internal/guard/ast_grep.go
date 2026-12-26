package guard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type Source struct {
	Dir   string
	Files []string
}

type astGrepMatch struct {
	File  string `json:"file"`
	Match string `json:"text"`
	Range struct {
		Start struct {
			Line int `json:"line"`
		} `json:"start"`
	} `json:"range"`
}

func astGrep(ctx context.Context, source Source, pattern, selector string, onMatch func(astGrepMatch)) error {
	files := make([]string, 0, len(source.Files))
	for _, file := range source.Files {
		if strings.HasSuffix(file, ".go") {
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return nil
	}

	args := []string{"run", "--pattern", pattern, "--lang", "go", "--json=stream"}
	if selector != "" {
		args = append(args, "--selector", selector)
	}
	args = append(args, files...)

	cmd := exec.CommandContext(ctx, "ast-grep", args...)
	cmd.Dir = source.Dir
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("ast-grep stdout: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ast-grep: %w", err)
	}

	decoder := json.NewDecoder(stdout)
	matched := false
	for {
		var match astGrepMatch
		err := decoder.Decode(&match)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			_ = cmd.Wait()
			return fmt.Errorf("parse ast-grep output: %w", err)
		}
		matched = true
		onMatch(match)
	}

	waitErr := cmd.Wait()
	if waitErr != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("ast-grep: %s", msg)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !matched {
			return nil
		}
		return fmt.Errorf("ast-grep: %w", waitErr)
	}
	return nil
}
