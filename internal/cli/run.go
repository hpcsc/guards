package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hpcsc/guards/internal/adapter/golang"
	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/hpcsc/guards/internal/model"
	"github.com/urfave/cli/v3"
)

func resolveRange(cmd *cli.Command) (base string, head string, headIsWorkingTree bool, err error) {
	baseFlag := cmd.String("base")
	positional := cmd.Args().First()
	hasBase := baseFlag != ""
	hasPositional := positional != ""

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

func runGuards(ctx context.Context, cmd *cli.Command) error {
	base, head, headIsWorkingTree, err := resolveRange(cmd)
	if err != nil {
		return err
	}

	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	layers, err := config.Load(wd)
	if err != nil {
		return err
	}

	adapter := golang.New(wd)

	baseModel, err := adapter.ModelAt(base, layers)
	if err != nil {
		return fmt.Errorf("build model at %s: %w", base, err)
	}

	var headModel model.Model
	if headIsWorkingTree {
		headModel, err = adapter.Model(layers)
	} else {
		headModel, err = adapter.ModelAt(head, layers)
	}
	if err != nil {
		if headIsWorkingTree {
			return fmt.Errorf("build model at working tree: %w", err)
		}
		return fmt.Errorf("build model at %s: %w", head, err)
	}

	added := headModel.AddedDepends(baseModel)
	findings := guard.NoImportUp(added, headModel, layers)

	out := cmd.Root().Writer
	for _, f := range findings {
		fmt.Fprintf(out, "%s: %s:%d: %s imports %s (up)\n", f.Check, f.File, f.Line, f.FromLayer, f.ToLayer)
	}

	if cmd.Bool("exit-code") && len(findings) > 0 {
		return fmt.Errorf("%d finding(s)", len(findings))
	}

	return nil
}
