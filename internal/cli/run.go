package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	"no-import-up":        guard.NoImportUp,
	"file-named-for-type": guard.FileNamedForType{}.Check,
}

func selectedGuards(ruleName string, checks []string) ([]core.Guard, error) {
	if ruleName != "" {
		g, ok := guardsByName[ruleName]
		if !ok {
			return nil, fmt.Errorf("unknown guard %q", ruleName)
		}
		return []core.Guard{g}, nil
	}

	guards := []core.Guard{guard.NoImportUp}
	seen := map[string]bool{"no-import-up": true}
	for _, name := range checks {
		g, ok := guardsByName[name]
		if !ok {
			return nil, fmt.Errorf("unknown guard %q", name)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		guards = append(guards, g)
	}
	return guards, nil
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
	guards, err := selectedGuards(ruleName, cfg.Checks)
	if err != nil {
		return err
	}

	runner := core.NewRunner(golang.New(wd), guards...)
	findings, err := runner.Run(base, head, headIsWorkingTree, cmd.Bool("all"), cfg.Layers)
	if err != nil {
		return err
	}

	if ruleName == "" {
		conventionFindings, err := runConventions(ctx, wd, base, head, headIsWorkingTree, cmd.Bool("all"), cfg.Conventions)
		if err != nil {
			return err
		}
		findings = append(findings, conventionFindings...)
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
	case f.Check == "file-named-for-type":
		text = fmt.Sprintf("%s: %s:%d: file name does not match a declared symbol", f.Check, f.File, f.Line)
	default:
		return fmt.Sprintf("%s: %s:%d: %s imports %s (up)", f.Check, f.File, f.Line, f.FromLayer, f.ToLayer)
	}
	if f.Guideline != "" {
		text += fmt.Sprintf(" (%s)", f.Guideline)
	}
	return text
}

func runConventions(ctx context.Context, wd, base, head string, headIsWorkingTree, all bool, conventions []config.Convention) ([]guard.Finding, error) {
	if len(conventions) == 0 {
		return nil, nil
	}

	files, err := changedFiles(ctx, wd, base, head, headIsWorkingTree, all)
	if err != nil {
		return nil, err
	}

	sourceDir := wd
	if !headIsWorkingTree {
		checkoutDir, err := os.MkdirTemp("", "guards-conventions-*")
		if err != nil {
			return nil, fmt.Errorf("create convention checkout: %w", err)
		}
		defer os.RemoveAll(checkoutDir)
		if err := checkoutFiles(ctx, wd, head, files, checkoutDir); err != nil {
			return nil, err
		}
		sourceDir = checkoutDir
	}

	source := guard.Source{Dir: sourceDir, Files: files}
	var findings []guard.Finding
	for _, c := range conventions {
		checker, err := guard.NewConventionChecker(guard.ConventionConfig{
			Kind:      c.Kind,
			Name:      c.Name,
			Pattern:   c.Pattern,
			Scope:     c.Scope,
			Guideline: c.Guideline,
		})
		if err != nil {
			return nil, err
		}
		conventionFindings, err := checker.Check(ctx, source)
		if err != nil {
			return nil, err
		}
		findings = append(findings, conventionFindings...)
	}
	return findings, nil
}

func checkoutFiles(ctx context.Context, wd, ref string, files []string, dir string) error {
	for _, file := range files {
		content, err := exec.CommandContext(ctx, "git", "-C", wd, "show", ref+":"+file).Output()
		if err != nil {
			return fmt.Errorf("show %s:%s: %w", ref, file, err)
		}
		target := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", target, err)
		}
		if err := os.WriteFile(target, content, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	return nil
}

func changedFiles(ctx context.Context, wd, base, head string, headIsWorkingTree, all bool) ([]string, error) {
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
	cmd := exec.CommandContext(ctx, "git", args...)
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
