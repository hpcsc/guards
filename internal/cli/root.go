package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/hpcsc/guards/internal/cli/version"
	"github.com/urfave/cli/v3"
)

const releaseRepository = "hpcsc/guards"

func Run(ctx context.Context) int {
	command := newCommand()
	if err := command.Run(ctx, os.Args); err != nil {
		color.Red(err.Error())
		return 1
	}

	return 0
}

func newCommand() *cli.Command {
	return &cli.Command{
		Name:                  "guards",
		Version:               version.Current(),
		EnableShellCompletion: true,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "base", Usage: "base ref to diff against; head defaults to the working tree"},
			&cli.BoolFlag{Name: "exit-code", Usage: "exit 1 when at least one finding exists"},
			&cli.BoolFlag{Name: "json", Usage: "print findings as JSON"},
			&cli.StringFlag{Name: "rule", Usage: "run only the named guard"},
			&cli.BoolFlag{Name: "all", Usage: "run over the whole tree instead of the changed surface"},
		},
		Action: runGuards,
		Commands: []*cli.Command{
			newVersionCommand(),
			newUpdateCommand(),
			newListCommand(),
		},
	}
}

func newVersionCommand() *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "print the tag guards was built from, or its commit when it has no tag",
		Action: func(_ context.Context, cmd *cli.Command) error {
			_, err := fmt.Fprintln(cmd.Root().Writer, version.Current())
			return err
		},
	}
}
