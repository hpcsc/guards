package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/hpcsc/guards/internal/adapter/golang"
	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/core"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/urfave/cli/v3"
)

func resolveRange(cmd *cli.Command) (base string, head string, headIsWorkingTree bool, err error) {
	baseFlag := cmd.String("base")
	positional := cmd.Args().First()
	hasBase := baseFlag != ""
	hasPositional := positional != ""

	if cmd.Bool("all") {
		return "", "", true, nil
	}

	if hasBase && hasPositional {
		return "", "", false, fmt.Errorf("--base and a positional range are mutually exclusive")
	}
	if !hasBase && !hasPositional {
		return "", "", false, fmt.Errorf("specify --base <ref> or a range like <from>..<to>")
	}

	if hasBase {
		return baseFlag, "", true, nil
	}

	before, after, found := strings.Cut(positional, "..")
	if !found {
		return "", "", false, fmt.Errorf("positional range %q must contain '..' separating two refs", positional)
	}
	if before == "" {
		return "", "", false, fmt.Errorf("positional range %q has no ref before '..'", positional)
	}
	if after == "" {
		return "", "", false, fmt.Errorf("positional range %q has no ref after '..'", positional)
	}
	return before, after, false, nil
}

var guardsByName = map[string]core.Guard{
	"no-import-up": guard.NoImportUp,
}

func runGuards(ctx context.Context, cmd *cli.Command) error {
	base, head, headIsWorkingTree, err := resolveRange(cmd)
	if err != nil {
		return err
	}

	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	cfg, err := config.Load(wd)
	if err != nil {
		return err
	}

	ruleName := cmd.String("rule")
	var guards []core.Guard
	if ruleName != "" {
		g, ok := guardsByName[ruleName]
		if !ok {
			return fmt.Errorf("unknown guard %q", ruleName)
		}
		guards = []core.Guard{g}
	} else {
		for _, g := range guardsByName {
			guards = append(guards, g)
		}
	}

	runner := core.NewRunner(golang.New(wd), guards...)
	findings, err := runner.Run(base, head, headIsWorkingTree, cmd.Bool("all"), cfg.Layers)
	if err != nil {
		return err
	}

	if ruleName == "" {
		files, err := changedFiles(wd, base, head, headIsWorkingTree, cmd.Bool("all"))
		if err != nil {
			return err
		}
		for _, c := range cfg.Conventions {
			var conventionFindings []guard.Finding
			switch c.Kind {
			case "forbid-name":
				conventionFindings, err = (guard.ForbidName{
					Name:      c.Name,
					Pattern:   c.Pattern,
					Guideline: c.Guideline,
				}).Check(files)
			case "require-pattern":
				conventionFindings, err = (guard.RequirePattern{
					Name:      c.Name,
					Pattern:   c.Pattern,
					Scope:     c.Scope,
					Guideline: c.Guideline,
				}).Check(files)
			}
			if err != nil {
				return err
			}
			findings = append(findings, conventionFindings...)
		}
	}

	out := cmd.Root().Writer

	if cmd.Bool("json") {
		if findings == nil {
			findings = []guard.Finding{}
		}
		data, err := json.Marshal(findings)
		if err != nil {
			return fmt.Errorf("marshal findings: %w", err)
		}
		fmt.Fprintf(out, "%s\n", data)
	} else {
		for _, f := range findings {
			fmt.Fprintf(out, "%s\n", formatFinding(f))
		}
	}

	if cmd.Bool("exit-code") && len(findings) > 0 {
		return fmt.Errorf("%d finding(s)", len(findings))
	}

	return nil
}

func formatFinding(f guard.Finding) string {
	var text string
	switch {
	case f.Match != "":
		text = fmt.Sprintf("%s: %s:%d: %s", f.Check, f.File, f.Line, f.Match)
	case f.Pattern != "":
		text = fmt.Sprintf("%s: %s: missing %s", f.Check, f.File, f.Pattern)
	default:
		return fmt.Sprintf("%s: %s:%d: %s imports %s (up)", f.Check, f.File, f.Line, f.FromLayer, f.ToLayer)
	}
	if f.Guideline != "" {
		text += fmt.Sprintf(" (%s)", f.Guideline)
	}
	return text
}

func changedFiles(wd, base, head string, headIsWorkingTree, all bool) ([]string, error) {
	var args []string
	if all {
		args = []string{"ls-files", "-z"}
	} else {
		args = []string{"diff", "--name-only", "--diff-filter=ACMR", "-z"}
		if headIsWorkingTree {
			args = append(args, base)
		} else {
			args = append(args, base+".."+head)
		}
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = wd
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("list changed files: %s", exitErr.Stderr)
		}
		return nil, fmt.Errorf("list changed files: %w", err)
	}
	parts := bytes.Split(out, []byte{0})
	files := make([]string, 0, len(parts))
	for _, part := range parts {
		if len(part) > 0 {
			files = append(files, string(part))
		}
	}
	return files, nil
}
