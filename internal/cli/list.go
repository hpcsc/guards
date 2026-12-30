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

	_, err = config.Load(wd)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(cmd.Root().Writer, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "KIND\tENGINE\tSTATUS")
	for _, kind := range guard.BuiltInKinds() {
		fmt.Fprintf(w, "%s\t%s\t%s\n", kind.Name, kind.Engine, "inactive")
	}
	return w.Flush()
}
