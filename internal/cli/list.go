package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/urfave/cli/v3"
)

func newListCommand() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "list built-in guard kinds and configured script guards",
		Action: listGuards,
	}
}

func listGuards(_ context.Context, cmd *cli.Command) error {
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	cfg, err := config.Load(wd)
	hasConfig := true
	if errors.Is(err, os.ErrNotExist) {
		hasConfig = false
	} else if err != nil {
		return err
	}

	enabled := map[string]bool{}
	if hasConfig {
		enabled["no-import-up"] = true
		for _, check := range cfg.Checks {
			enabled[check] = true
		}
		for _, convention := range cfg.Conventions {
			enabled[convention.Kind] = true
		}
	}

	w := tabwriter.NewWriter(cmd.Root().Writer, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "KIND\tENGINE\tSTATUS")
	for _, kind := range guard.BuiltInKinds() {
		status := "inactive"
		if enabled[kind.Name] {
			status = "enabled"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", kind.Name, kind.Engine, status)
	}
	for _, script := range cfg.Scripts {
		fmt.Fprintf(w, "%s\t%s\t%s\n", script, "script", "enabled")
	}
	return w.Flush()
}
