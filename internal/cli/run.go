package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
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

	var guards []core.Guard
	if ruleName := cmd.String("rule"); ruleName != "" {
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
			fmt.Fprintf(out, "%s: %s:%d: %s imports %s (up)\n", f.Check, f.File, f.Line, f.FromLayer, f.ToLayer)
		}
	}

	if cmd.Bool("exit-code") && len(findings) > 0 {
		return fmt.Errorf("%d finding(s)", len(findings))
	}

	return nil
}
