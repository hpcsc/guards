//go:build unit

package cli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hpcsc/guards/internal/config"
	"github.com/hpcsc/guards/internal/guard"
	"github.com/hpcsc/guards/internal/model"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestResolveRange(t *testing.T) {
	makeCmd := func(base string, positional string) *cli.Command {
		cmd := &cli.Command{
			Name: "guards",
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "base"},
			},
			Writer:    io.Discard,
			ErrWriter: io.Discard,
			Action:    func(context.Context, *cli.Command) error { return nil },
		}
		var argv []string
		if base != "" {
			argv = append(argv, "--base", base)
		}
		if positional != "" {
			argv = append(argv, positional)
		}
		err := cmd.Run(context.Background(), append([]string{"guards"}, argv...))
		_ = err
		return cmd
	}

	t.Run("base flag", func(t *testing.T) {
		t.Run("yields base from flag and head as working tree", func(t *testing.T) {
			cmd := makeCmd("main", "")

			base, head, headIsWorkingTree, err := resolveRange(cmd)
			require.NoError(t, err)
			require.Equal(t, "main", base)
			require.Equal(t, "", head)
			require.True(t, headIsWorkingTree)
		})
	})

	t.Run("from..to", func(t *testing.T) {
		t.Run("yields base from first ref and head from second", func(t *testing.T) {
			cmd := makeCmd("", "origin/main..HEAD")

			base, head, headIsWorkingTree, err := resolveRange(cmd)
			require.NoError(t, err)
			require.Equal(t, "origin/main", base)
			require.Equal(t, "HEAD", head)
			require.False(t, headIsWorkingTree)
		})
	})

	t.Run("both", func(t *testing.T) {
		t.Run("refuses --base and positional together", func(t *testing.T) {
			cmd := makeCmd("main", "origin/main..HEAD")

			_, _, _, err := resolveRange(cmd)
			require.Error(t, err)
			require.Contains(t, err.Error(), "mutually exclusive")
		})
	})

	t.Run("neither", func(t *testing.T) {
		t.Run("refuses when no base and no positional", func(t *testing.T) {
			cmd := makeCmd("", "")

			_, _, _, err := resolveRange(cmd)
			require.Error(t, err)
		})
	})

	t.Run("malformed positional", func(t *testing.T) {
		t.Run("refuses positional without ..", func(t *testing.T) {
			cmd := makeCmd("", "HEAD")

			_, _, _, err := resolveRange(cmd)
			require.Error(t, err)
			require.Contains(t, err.Error(), "..")
		})

		t.Run("refuses positional with empty before", func(t *testing.T) {
			cmd := makeCmd("", "..HEAD")

			_, _, _, err := resolveRange(cmd)
			require.Error(t, err)
			require.Contains(t, err.Error(), "before")
		})

		t.Run("refuses positional with empty after", func(t *testing.T) {
			cmd := makeCmd("", "origin/main..")

			_, _, _, err := resolveRange(cmd)
			require.Error(t, err)
			require.Contains(t, err.Error(), "after")
		})
	})
}

func TestRunGuards(t *testing.T) {
	t.Run("range error", func(t *testing.T) {
		cmd := &cli.Command{
			Name:      "guards",
			Writer:    io.Discard,
			ErrWriter: io.Discard,
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "base"},
				&cli.BoolFlag{Name: "exit-code"},
			},
			Action: func(context.Context, *cli.Command) error { return nil },
		}
		// Run the command so Root is populated and flags are set up
		_ = cmd.Run(context.Background(), []string{"guards"})
		err := runGuards(context.Background(), cmd)
		require.Error(t, err)
	})

	t.Run("unit-level guard", func(t *testing.T) {
		t.Run("computes findings from added depends", func(t *testing.T) {
			layers := config.Layers{
				Order: []string{"cli", "foundation"},
				Map: map[string][]string{
					"cli":        {"cmd/"},
					"foundation": {"internal/"},
				},
			}

			added := []model.Dep{
				{From: "testmod/internal/x", To: "testmod/cmd/y", SourceFile: "internal/x/x.go", SourceLine: 5},
			}
			head := model.Snapshot{
				Modules: []model.Module{
					{ID: "testmod/internal/x", Layer: "foundation"},
					{ID: "testmod/cmd/y", Layer: "cli"},
				},
			}

			findings := guard.NoImportUp(model.Diff{AddedDeps: added}, head, layers)
			require.Len(t, findings, 1)
			require.Equal(t, "no-import-up", findings[0].Check)
			require.Equal(t, "internal/x/x.go", findings[0].File)
			require.Equal(t, 5, findings[0].Line)
			require.Equal(t, "foundation", findings[0].FromLayer)
			require.Equal(t, "cli", findings[0].ToLayer)
		})
	})


}

func TestChangedFiles(t *testing.T) {
	t.Run("range", func(t *testing.T) {
		t.Run("lists changed files from the target directory for a positional range", func(t *testing.T) {
			dir := repoWithConventionConfig(t)
			writeFile(t, dir, "internal/new.go", "package internal\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "third")

			files, err := changedFiles(context.Background(), dir, "HEAD~1", "HEAD", false, false)
			require.NoError(t, err)
			require.Equal(t, []string{"internal/new.go"}, files)
		})

		t.Run("lists tracked files when all is set", func(t *testing.T) {
			dir := repoWithConventionConfig(t)

			files, err := changedFiles(context.Background(), dir, "", "", true, true)
			require.NoError(t, err)
			require.Contains(t, files, ".guards.yml")
			require.Contains(t, files, "internal/util.go")
		})

		t.Run("returns an error outside a git repository", func(t *testing.T) {
			_, err := changedFiles(context.Background(), t.TempDir(), "HEAD~1", "", true, false)
			require.ErrorContains(t, err, "Not a git repository")
		})

		t.Run("returns an error when git cannot start", func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			_, err := changedFiles(context.Background(), t.TempDir(), "HEAD~1", "", true, false)
			require.ErrorContains(t, err, "list changed files")
		})

		t.Run("stops when the context is canceled", func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, err := changedFiles(ctx, t.TempDir(), "HEAD~1", "", true, false)
			require.ErrorIs(t, err, context.Canceled)
		})
	})
}

func TestCheckoutFiles(t *testing.T) {
	t.Run("writes the files at head into the target directory", func(t *testing.T) {
		dir := repoWithConventionConfig(t)
		writeFile(t, dir, "internal/new.go", "package internal\n\nfunc shouldDo() {}\n")
		execCmd(t, dir, "git", "add", ".")
		execCmd(t, dir, "git", "commit", "-m", "second")

		target := t.TempDir()
		err := checkoutFiles(context.Background(), dir, "HEAD", []string{"internal/new.go"}, target)
		require.NoError(t, err)
		content, err := os.ReadFile(filepath.Join(target, "internal", "new.go"))
		require.NoError(t, err)
		require.Equal(t, "package internal\n\nfunc shouldDo() {}\n", string(content))
	})

	t.Run("returns an error when the ref does not contain a file", func(t *testing.T) {
		dir := repoWithConventionConfig(t)
		err := checkoutFiles(context.Background(), dir, "HEAD~1", []string{"internal/new.go"}, t.TempDir())
		require.ErrorContains(t, err, "show")
	})
}

func TestRunCommand(t *testing.T) {
	t.Run("end-to-end", func(t *testing.T) {
		t.Run("a branch with an up import reports a finding and exits 1 with --exit-code", func(t *testing.T) {
			dir := repoWithNewUpImport(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--exit-code"})
			require.Error(t, err)
			require.Contains(t, err.Error(), "finding")
			require.Contains(t, stdout.String(), "no-import-up")
			require.Contains(t, stdout.String(), "internal/util.go")
		})

		t.Run("a clean branch exits 0 with --exit-code", func(t *testing.T) {
			dir := repoWithoutChanges(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--exit-code"})
			require.NoError(t, err)
			require.Empty(t, stdout.String())
		})

		t.Run("a pre-existing violation produces no finding", func(t *testing.T) {
			dir := repoWithPreExistingViolation(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.NoError(t, err)
			require.Empty(t, stdout.String())
		})

		t.Run("--json prints findings as a JSON list", func(t *testing.T) {
			dir := repoWithNewUpImport(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.Len(t, parsed, 1)
			require.Equal(t, "no-import-up", parsed[0]["check"])
			require.Equal(t, "internal/util.go", parsed[0]["file"])
			require.NotNil(t, parsed[0]["line"])
			require.NotNil(t, parsed[0]["from_layer"])
			require.NotNil(t, parsed[0]["to_layer"])
		})

		t.Run("--json prints empty list when no findings", func(t *testing.T) {
			dir := repoWithoutChanges(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)
			require.Equal(t, "[]\n", stdout.String())
		})

		t.Run("--rule no-import-up runs only the named guard", func(t *testing.T) {
			dir := repoWithNewUpImport(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
					&cli.StringFlag{Name: "rule"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--rule", "no-import-up"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-import-up")
		})

		t.Run("--rule with unknown guard returns an error", func(t *testing.T) {
			dir := repoWithoutChanges(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
					&cli.StringFlag{Name: "rule"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--rule", "no-such-guard"})
			require.Error(t, err)
			require.Contains(t, err.Error(), "no-such-guard")
		})

		t.Run("--all reports a pre-existing violation", func(t *testing.T) {
			dir := repoWithPreExistingViolation(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
					&cli.StringFlag{Name: "rule"},
					&cli.BoolFlag{Name: "all"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--all"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-import-up")
			require.Contains(t, stdout.String(), "internal/util.go")
		})

		t.Run("--all on a tree with no violations reports none", func(t *testing.T) {
			dir := repoWithoutChanges(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
					&cli.StringFlag{Name: "rule"},
					&cli.BoolFlag{Name: "all"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--all"})
			require.NoError(t, err)
			require.Empty(t, stdout.String())
		})

		t.Run("without --all a pre-existing violation is unreported", func(t *testing.T) {
			dir := repoWithPreExistingViolation(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
					&cli.StringFlag{Name: "rule"},
					&cli.BoolFlag{Name: "all"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.NoError(t, err)
			require.Empty(t, stdout.String())
		})

		t.Run("an invalid convention in config is reported", func(t *testing.T) {
			dir := t.TempDir()
			initGit(t, dir)
			writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
conventions:
  - kind: mystery
    name: x
    pattern: p
    guideline: g
`)
			writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
			writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
			writeFile(t, dir, "internal/util.go", "package internal\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "first")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{&cli.StringFlag{Name: "base"}, &cli.BoolFlag{Name: "all"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--all"})
			require.Error(t, err)
			require.ErrorContains(t, err, "unknown kind")
		})

		t.Run("a config with conventions still runs layer checks", func(t *testing.T) {
			dir := t.TempDir()
			initGit(t, dir)
			writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
conventions:
  - kind: forbid-name
    name: no-should
    pattern: "^(should|may|might)"
    guideline: naming.md §4
`)
			writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
			writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
			writeFile(t, dir, "internal/util.go", `package internal

import "testmod/cmd/cli"

var _ = cli.X{}
`)
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "first")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "all"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--all"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-import-up: internal/util.go:3: foundation imports cli (up)")
		})

		t.Run("convention checks inspect only changed files for the range", func(t *testing.T) {
			dir := repoWithConventionConfig(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)
			require.Equal(t, "[]\n", stdout.String())
		})

		t.Run("a changed file breaking a convention check reports the finding", func(t *testing.T) {
			dir := repoWithConventionConfig(t)
			writeFile(t, dir, "internal/new_test.go", "package internal\n\nfunc shouldDo() {}\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "second")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
					&cli.StringFlag{Name: "rule"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.Len(t, parsed, 2)
			require.Equal(t, "no-should", parsed[0]["check"])
			require.Equal(t, "internal/new_test.go", parsed[0]["file"])
			require.Equal(t, "shouldDo", parsed[0]["match"])
			require.Equal(t, "naming.md §4", parsed[0]["guideline"])
			require.Equal(t, "unit-build-tag", parsed[1]["check"])
			require.Equal(t, "internal/new_test.go", parsed[1]["file"])
			require.Equal(t, "//go:build unit", parsed[1]["pattern"])
			require.Equal(t, "go/testing-patterns.md", parsed[1]["guideline"])
		})

		t.Run("a range with no convention-breaking changes reports no convention finding", func(t *testing.T) {
			dir := repoWithConventionConfig(t)
			writeFile(t, dir, "internal/new_test.go", "//go:build unit\n\npackage internal\n\nfunc doWork() {}\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "second")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "exit-code"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)
			require.Equal(t, "[]\n", stdout.String())
		})

		t.Run("text output renders convention findings", func(t *testing.T) {
			dir := repoWithConventionConfig(t)
			writeFile(t, dir, "internal/new_test.go", "package internal\n\nfunc shouldDo() {}\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "second")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-should: internal/new_test.go:3: shouldDo (naming.md §4)\n")
			require.Contains(t, stdout.String(), "unit-build-tag: internal/new_test.go: missing //go:build unit (go/testing-patterns.md)\n")
		})

		t.Run("a positional range runs convention checks over its changed files", func(t *testing.T) {
			dir := repoWithConventionConfig(t)
			writeFile(t, dir, "internal/new_test.go", "package internal\n\nfunc shouldDo() {}\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "second")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "HEAD~1..HEAD", "--json"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-should")
			require.Contains(t, stdout.String(), "unit-build-tag")
		})

		t.Run("a positional range checks conventions at head rather than in the working tree", func(t *testing.T) {
			dir := repoWithConventionConfig(t)
			writeFile(t, dir, "internal/new_test.go", "package internal\n\nfunc shouldDo() {}\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "second")
			writeFile(t, dir, "internal/new_test.go", "//go:build unit\n\npackage internal\n\nfunc doWork() {}\n")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "HEAD~1..HEAD", "--json"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), `"check":"no-should"`)
			require.Contains(t, stdout.String(), `"check":"unit-build-tag"`)
		})

		t.Run("--all outside a git repository without conventions runs layer checks", func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
`)
			writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
			writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
			writeFile(t, dir, "internal/util.go", `package internal

import "testmod/cmd/cli"

var _ = cli.X{}
`)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "all"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--all"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-import-up")
		})

		t.Run("a convention check error is reported", func(t *testing.T) {
			dir := t.TempDir()
			initGit(t, dir)
			writeFile(t, dir, ".guards.yml", `layers:
  order: [foundation]
  map:
    foundation: ["internal/"]
conventions:
  - kind: forbid-name
    name: bad-pattern
    pattern: "("
    guideline: naming.md §4
`)
			writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
			writeFile(t, dir, "internal/util.go", "package internal\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "first")
			writeFile(t, dir, "internal/util.go", "package internal\n\nfunc F() {}\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "second")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.ErrorContains(t, err, "compile pattern")
		})

		t.Run("--all outside a git repository reports the changed-files error", func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, ".guards.yml", `layers:
  order: [foundation]
  map:
    foundation: ["internal/"]
conventions:
  - kind: forbid-name
    name: no-should
    pattern: "^(should|may|might)"
    guideline: naming.md §4
`)
			writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
			writeFile(t, dir, "internal/util.go", "package internal\n")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "all"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--all"})
			require.ErrorContains(t, err, "list changed files")
		})

		t.Run("--rule suppresses convention checks", func(t *testing.T) {
			dir := repoWithConventionConfig(t)
			writeFile(t, dir, "internal/new_test.go", "package internal\n\nfunc shouldDo() {}\n")
			execCmd(t, dir, "git", "add", ".")
			execCmd(t, dir, "git", "commit", "-m", "second")

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.StringFlag{Name: "rule"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}
			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--rule", "no-import-up"})
			require.NoError(t, err)
			require.Empty(t, stdout.String())
		})

		t.Run("a violation newly introduced reports a finding", func(t *testing.T) {
			dir := repoWithNewUpImport(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			err = os.Chdir(dir)
			require.NoError(t, err)
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-import-up")
		})

		t.Run("--rule file-named-for-type runs only the file-naming check without a config entry", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, nil)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.StringFlag{Name: "rule"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--rule", "file-named-for-type", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.Len(t, parsed, 1)
			require.Equal(t, "file-named-for-type", parsed[0]["check"])
			require.Equal(t, "internal/helper.go", parsed[0]["file"])
			require.Equal(t, float64(3), parsed[0]["line"])
			require.NotContains(t, parsed[0], "from_layer")
			require.NotContains(t, parsed[0], "to_layer")
		})

		t.Run("a config with checks enables file-named-for-type alongside existing guards", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, []string{"file-named-for-type"})

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.Len(t, parsed, 2)
			require.ElementsMatch(t, []string{"no-import-up", "file-named-for-type"}, []string{
				parsed[0]["check"].(string),
				parsed[1]["check"].(string),
			})
		})

		t.Run("a config that names both checks runs each once", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, []string{"no-import-up", "file-named-for-type"})

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.Len(t, parsed, 2)
			require.ElementsMatch(t, []string{"no-import-up", "file-named-for-type"}, []string{
				parsed[0]["check"].(string),
				parsed[1]["check"].(string),
			})
		})

		t.Run("a config that repeats a check name runs it once", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, []string{"file-named-for-type", "file-named-for-type"})

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.Len(t, parsed, 2)
			require.Equal(t, "no-import-up", parsed[0]["check"])
			require.Equal(t, "file-named-for-type", parsed[1]["check"])
		})

		t.Run("a config without the checks entry does not enable file-named-for-type", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, nil)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.NoError(t, err)
			require.Contains(t, stdout.String(), "no-import-up")
			require.NotContains(t, stdout.String(), "file-named-for-type")
		})

		t.Run("text output describes the file-naming violation with file line and check name", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, []string{"file-named-for-type"})

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.StringFlag{Name: "rule"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--rule", "file-named-for-type"})
			require.NoError(t, err)
			require.Equal(t, "file-named-for-type: internal/helper.go:3: file name does not match a declared symbol\n", stdout.String())
		})

		t.Run("an unknown check after a valid check in config is reported", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, []string{"file-named-for-type", "mystery"})

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.ErrorContains(t, err, `unknown guard "mystery"`)
		})

		t.Run("an unknown check in config is reported", func(t *testing.T) {
			dir := repoWithMismatchedFileAndUpImport(t, []string{"mystery"})

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1"})
			require.ErrorContains(t, err, `unknown guard "mystery"`)
		})

		t.Run("a diff range reports newly mismatched files and ignores untouched pre-existing ones", func(t *testing.T) {
			dir := repoWithFileNamingRange(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--base", "HEAD~1", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.ElementsMatch(t, []map[string]any{
				{"check": "file-named-for-type", "file": "internal/reader.go", "line": float64(3)},
				{"check": "file-named-for-type", "file": "internal/unrelated.go", "line": float64(3)},
			}, parsed)
		})

		t.Run("a positional range reports file-naming findings at head", func(t *testing.T) {
			dir := repoWithFileNamingRange(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "HEAD~1..HEAD", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.ElementsMatch(t, []map[string]any{
				{"check": "file-named-for-type", "file": "internal/reader.go", "line": float64(3)},
				{"check": "file-named-for-type", "file": "internal/unrelated.go", "line": float64(3)},
			}, parsed)
		})

		t.Run("--all with the check enabled reports mismatched files across the tree", func(t *testing.T) {
			dir := repoWithFileNamingRange(t)

			var stdout, stderr strings.Builder
			cmd := &cli.Command{
				Name:      "guards",
				Writer:    &stdout,
				ErrWriter: &stderr,
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "all"},
					&cli.BoolFlag{Name: "json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return runGuards(ctx, cmd)
				},
			}

			origDir, err := os.Getwd()
			require.NoError(t, err)
			require.NoError(t, os.Chdir(dir))
			defer os.Chdir(origDir)

			err = cmd.Run(context.Background(), []string{"guards", "--all", "--json"})
			require.NoError(t, err)

			var parsed []map[string]any
			require.NoError(t, json.Unmarshal([]byte(stdout.String()), &parsed))
			require.ElementsMatch(t, []map[string]any{
				{"check": "file-named-for-type", "file": "internal/legacy.go", "line": float64(3)},
				{"check": "file-named-for-type", "file": "internal/reader.go", "line": float64(3)},
				{"check": "file-named-for-type", "file": "internal/unrelated.go", "line": float64(3)},
			}, parsed)
		})
	})
}

// repoWithConventionConfig creates a repo with a forbidden-name and a require-pattern check.
func repoWithConventionConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	initGit(t, dir)

	writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
conventions:
  - kind: forbid-name
    name: no-should
    pattern: "^(should|may|might)"
    guideline: naming.md §4
  - kind: require-pattern
    name: unit-build-tag
    pattern: "//go:build unit"
    scope: "*_test.go"
    guideline: go/testing-patterns.md
`)
	writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
	writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
	writeFile(t, dir, "internal/util.go", "//go:build unit\n\npackage internal\n\nfunc shouldDo() {}\n")

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "first")

	// A clean change leaves the pre-existing convention violation untouched.
	writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n\ntype Y struct{}\n")
	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "second")

	return dir
}

// repoWithNewUpImport creates a git repo where HEAD introduces an up-import from foundation to cli.
func repoWithNewUpImport(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	initGit(t, dir)

	writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
`)
	writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
	// cli layer: an importable package under cmd/
	writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
	// foundation layer
	writeFile(t, dir, "internal/util.go", "package internal\n")

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "first")

	// Now introduce an import from foundation (internal) to cli (cmd/cli) — up
	writeFile(t, dir, "internal/util.go", `package internal

import "testmod/cmd/cli"

var _ = cli.X{}
`)

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "second")

	return dir
}

func repoWithoutChanges(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	initGit(t, dir)

	writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
`)
	writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
	writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
	writeFile(t, dir, "internal/util.go", "package internal\n")

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "first")

	// Add a clean second commit that imports downward (cli -> foundation)
	writeFile(t, dir, "cmd/cli/cli.go", `package cli

import "testmod/internal"

func F() {
	_ = internal.S{}
}
`)
	writeFile(t, dir, "internal/util.go", `package internal

type S struct{}
`)

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "second")

	return dir
}

func repoWithMismatchedFileAndUpImport(t *testing.T, checks []string) string {
	t.Helper()
	dir := t.TempDir()

	initGit(t, dir)

	cfg := `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
`
	if len(checks) > 0 {
		cfg += "checks:\n"
		for _, check := range checks {
			cfg += "  - " + check + "\n"
		}
	}
	writeFile(t, dir, ".guards.yml", cfg)
	writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
	writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
	writeFile(t, dir, "internal/util.go", "package internal\n")

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "first")

	writeFile(t, dir, "internal/util.go", `package internal

import "testmod/cmd/cli"

var _ = cli.X{}
`)
	writeFile(t, dir, "internal/helper.go", "package internal\n\ntype SomethingElse struct{}\n")

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "second")

	return dir
}

func repoWithFileNamingRange(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	initGit(t, dir)

	writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
checks:
  - file-named-for-type
`)
	writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
	writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype Cli struct{}\n")
	writeFile(t, dir, "internal/legacy.go", "package internal\n\ntype OldName struct{}\n")
	writeFile(t, dir, "internal/reader.go", "package internal\n\ntype Reader struct{}\n")

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "first")

	writeFile(t, dir, "internal/reader.go", "package internal\n\ntype Other struct{}\n")
	writeFile(t, dir, "internal/unrelated.go", "package internal\n\ntype SomethingElse struct{}\n")

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "second")

	return dir
}

func repoWithPreExistingViolation(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	initGit(t, dir)

	writeFile(t, dir, ".guards.yml", `layers:
  order: [cli, foundation]
  map:
    cli: ["cmd/"]
    foundation: ["internal/"]
`)
	writeFile(t, dir, "go.mod", "module testmod\n\ngo 1.27\n")
	writeFile(t, dir, "cmd/cli/cli.go", "package cli\n\ntype X struct{}\n")
	// The violation exists in the first commit: internal imports cli (up)
	writeFile(t, dir, "internal/util.go", `package internal

import "testmod/cmd/cli"

var _ = cli.X{}
`)

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "first with pre-existing up import")

	// Second commit changes internal/util.go but keeps the same up-import — no new depends
	writeFile(t, dir, "internal/util.go", `package internal

import "testmod/cmd/cli"

var _ = cli.X{}

func F() string { return "hello" }
`)

	execCmd(t, dir, "git", "add", ".")
	execCmd(t, dir, "git", "commit", "-m", "second")

	return dir
}

func initGit(t *testing.T, dir string) {
	t.Helper()
	execCmd(t, dir, "git", "init")
	execCmd(t, dir, "git", "config", "user.email", "test@test")
	execCmd(t, dir, "git", "config", "user.name", "test")
	execCmd(t, dir, "git", "config", "commit.gpgSign", "false")
	execCmd(t, dir, "git", "config", "tag.gpgSign", "false")
}

func execCmd(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %s: %v", name, args, string(out), err)
	}
}

func writeFile(t *testing.T, dir, path, content string) {
	t.Helper()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
