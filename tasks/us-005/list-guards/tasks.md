## Contents
1. Task 1: Read script guard paths from the config file
2. Task 2: Define the catalog of built-in kinds and their engines
3. Task 3: Add the `guards list` subcommand with missing-config handling
4. Task 4: Mark built-in kinds enabled by the repository config
5. Task 5: Show configured script guards with their path

## Story Reference
`guards list` prints a table of every built-in guard kind the tool can run, showing the kind name, the engine that runs it (`adapter` or `ast-grep`), and a status marking enabled kinds distinctly from inactive ones. It also lists each script guard declared under the `scripts` key of `.guards.yml` with its path. When run outside a repository or in a directory with no `.guards.yml`, `guards list` exits successfully and prints all built-in kinds as inactive.

Story: US-005 in `user-stories/guards.md` (Goals: G1).

## Boundaries
**Out of scope:** executing script guards, passing changed files to scripts, or turning script output into findings; resolving git comparison ranges, building snapshots, invoking `ast-grep`, or running built-in guards during `guards list`; built-in kinds that are not implemented in the binary (such as cycle or coverage checks before those guards exist); machine-readable JSON flags or color-only state markers on `guards list`; git repository discovery above the current working directory (configuration lookup matches `config.Load` in the current working directory).
**Deferred:** running script guards during a normal `guards` run; scaffolding a default `.guards.yml` with an init command; commit-gate integration.

## Codebase Context
- The CLI uses `urfave/cli/v3`. `internal/cli/root.go` builds the root command (`newCommand`) and registers subcommands (`newVersionCommand`, `newUpdateCommand`) under `Commands`. Subcommands write to `cmd.Root().Writer` (see `internal/cli/root.go:50` and `internal/cli/update.go:62`).
- `internal/config/layers.go` defines `Settings` (`Layers`, `Conventions`, `Checks`), `Parse`, and `Settings.Validate`. `Conventions` entries carry a `Kind` field (`forbid-name` or `require-pattern`), validated in `Convention.Validate`. `Parse` currently ignores the top-level `scripts` key.
- `internal/config/load.go` `Load(dir)` reads `.guards.yml` from the given directory, wrapping a missing file with `%w` around `os.ErrNotExist`, and otherwise calls `Parse` and `Validate`.
- Model guards that actually run live in `internal/cli/run.go` `guardsByName` (`no-import-up`, `file-named-for-type`). `selectedGuards` always runs `guard.NoImportUp` by default and additionally runs each name in `checks`. Convention kinds run via `guard.NewConventionChecker` in `internal/guard/convention_checker.go` (`forbid-name`, `require-pattern`), which shell out to `ast-grep`. Other names mentioned in the proposal (such as `no-cycles`) are not implemented in `guardsByName` yet.
- Tests in `internal/config`, `internal/guard`, and `internal/cli` use the `//go:build unit` build tag, package `config_test` / `guard_test` or `cli`, one umbrella `Test...` per type under test with `t.Run` groups, `testify/require` assertions, and run with `-tags=unit` (`task test:unit`).

## Tasks

### Task 1: Read script guard paths from the config file

**Behavior:** `config.Parse` and `config.Load` accept the top-level `scripts` list in `.guards.yml` and expose its entries in order on a `Scripts` field of `config.Settings`. A config with no `scripts` key yields an empty `Scripts` list. Validation refuses a script entry that is an empty string, naming its position, consistent with existing check-name validation.

**Acceptance Criteria:**
- [ ] Parsing a valid config containing a `scripts` list exposes each script path in order on `Settings.Scripts`
- [ ] `config.Load` on a directory whose `.guards.yml` declares `scripts` returns the same script paths on `Settings.Scripts`
- [ ] Parsing a config without `scripts` succeeds and yields no script entries
- [ ] Validation rejects an empty script path with an error identifying the script entry

**Affected Files/Modules:**
- `internal/config/layers.go` — add `Scripts` to `Settings`, decode the `scripts` key in `Parse`, and validate script entries in `Validate`
- `internal/config/layers_test.go` — cover `scripts` parsing and empty-script validation under the existing `parse` and `validate` groups
- `internal/config/load_test.go` — cover loading a `.guards.yml` that declares scripts

**Patterns to Follow:**
- `internal/config/layers.go:25-62`
- `internal/config/layers_test.go:13-39`
- `internal/config/load_test.go:45-68`

**Testable:** Yes — tests are written in this task.

**Certainty:** high — mirrors the existing `Checks` parsing, validation, and tests in `internal/config/layers.go` and `layers_test.go`.

**Blast radius:** low — additive config field; no existing config without `scripts` changes behavior.

**Verification:** go test -tags=unit ./internal/config/...

**Depends on:** None

### Task 2: Define the catalog of built-in kinds and their engines

**Behavior:** The `guard` package exposes a `Kind` type (with `Name` and `Engine` fields) and a `BuiltInKinds` function returning every built-in kind the tool can run with its engine: `no-import-up` and `file-named-for-type` on the `adapter` engine, and `forbid-name` and `require-pattern` on the `ast-grep` engine. The returned list is in a deterministic order and is independent of the caller mutating the returned slice. A test confirms the catalog's convention kinds match the kinds supported by convention-checker construction, and that adapter kinds are exactly the model guards the runner dispatches by name.

**Acceptance Criteria:**
- [ ] `BuiltInKinds` returns `no-import-up` and `file-named-for-type` with engine `adapter`
- [ ] `BuiltInKinds` returns `forbid-name` and `require-pattern` with engine `ast-grep`
- [ ] Every `convention` kind accepted by `NewConventionChecker` appears in the catalog with engine `ast-grep`, and every catalog `ast-grep` kind is accepted by `NewConventionChecker`
- [ ] The catalog's `adapter` kinds are exactly the model guard names registered in `guardsByName`
- [ ] Repeated calls to `BuiltInKinds` return the same names and engines in the same order

**Affected Files/Modules:**
- `internal/guard/kind.go` — new file defining `Kind` and `BuiltInKinds`
- `internal/guard/kind_test.go` — new file testing the catalog and its agreement with convention kinds
- `internal/cli/list_test.go` — new file (initial test function) checking catalog agreement with the model guards in `guardsByName`

**Patterns to Follow:**
- `internal/guard/convention_checker.go:20-36`
- `internal/guard/no_import_up_test.go:1-20`

**Testable:** Yes — tests are written in this task.

**Certainty:** medium — kind registries exist in `convention_checker.go` and `run.go`, but no single catalog combines model and convention kinds with an engine label.

**Blast radius:** low — read-only catalog addition; existing run behavior is unchanged.

**Verification:** go test -tags=unit ./internal/guard/... ./internal/cli/...

**Depends on:** None

### Task 3: Add the `guards list` subcommand with missing-config handling

**Behavior:** The root `guards` command registers a `list` subcommand. Running `guards list` prints a plain-text table to the command's root writer with a header and one row per built-in kind from the catalog, showing the kind name, its engine (`adapter` or `ast-grep`), and a status column marking every built-in kind `inactive`. When `.guards.yml` is absent in the current working directory — including outside any git repository — `guards list` exits without error, requires no range flags or arguments, and prints all built-in kinds as inactive. `guards list` never runs guards, invokes `ast-grep`, or shells out to git. A `.guards.yml` that exists but fails to parse or validate returns an error.

**Acceptance Criteria:**
- [ ] `newCommand` registers `list` alongside `version` and `update`
- [ ] Running `guards list` with no arguments in a directory with no `.guards.yml` succeeds and prints a table containing every catalog kind with engine `adapter` or `ast-grep` and status `inactive`
- [ ] Running `guards list` outside a git repository succeeds and prints no script rows and all built-in kinds as inactive
- [ ] `guards list` requires neither `--base` nor a positional range and does not invoke git or `ast-grep` (for example, it succeeds with an empty `PATH` when git and `ast-grep` would be unreachable)
- [ ] A malformed or invalid `.guards.yml` in the current directory causes `guards list` to return an error

**Affected Files/Modules:**
- `internal/cli/list.go` — new file implementing the `list` command and table output
- `internal/cli/root.go` — register the new `list` command in `Commands`
- `internal/cli/root_test.go` — extend the subcommand registration check to require `list`
- `internal/cli/list_test.go` — cover command behavior through running the command with a buffer writer and a temporary working directory per subtest

**Patterns to Follow:**
- `internal/cli/root.go:25-54`
- `internal/cli/update.go:21-32`
- `internal/config/load.go:11-26`
- `internal/cli/run_test.go:230-260`

**Testable:** Yes — tests are written in this task.

**Certainty:** medium — subcommand registration and writer patterns are established in `root.go` and `update.go`, but existing commands treat a missing config as an error rather than a valid input.

**Blast radius:** low — read-only command, does not alter the existing guard run path.

**Verification:** go test -tags=unit ./internal/cli/...

**Depends on:** Task 2

### Task 4: Mark built-in kinds enabled by the repository config

**Behavior:** When a valid `.guards.yml` exists in the current working directory, `guards list` marks built-in kinds enabled in that config as `enabled` and others as `inactive`, with visibly distinct status text in the status column. A model kind is enabled when it is named in `checks` or is `no-import-up`, which the runner always enables by default when a config is loaded; other model kinds are `inactive` unless listed in `checks`. A convention kind (`forbid-name` or `require-pattern`) is enabled when at least one convention entry in `conventions` uses that kind, and is `inactive` when no convention entry uses it. Rows for enabled kinds still show the kind's name and engine.

**Acceptance Criteria:**
- [ ] A config listing `file-named-for-type` in `checks` marks `file-named-for-type` as `enabled` and `no-import-up` as `enabled`
- [ ] A config omitting `file-named-for-type` from `checks` marks `file-named-for-type` as `inactive`
- [ ] A config with a `forbid-name` convention and no `require-pattern` convention marks `forbid-name` as `enabled` and `require-pattern` as `inactive`
- [ ] Enabled rows carry the `enabled` label while inactive rows carry the `inactive` label, so the two states are distinguishable in plain output without color
- [ ] `guards list` returns success and runs no checks when enabled guards are present in a repository with no git range configured

**Affected Files/Modules:**
- `internal/cli/list.go` — derive per-kind enabled state from loaded `config.Settings` and render it in the status column
- `internal/cli/list_test.go` — cover mixed enabled and inactive model and convention kinds, and defaults when `checks` and `conventions` are omitted

**Patterns to Follow:**
- `internal/cli/run.go:54-82`
- `internal/config/layers.go:64-88`

**Testable:** Yes — tests are written in this task.

**Certainty:** medium — `selectedGuards` and convention execution define how config selects guards, but listing computes status per kind rather than assembling runnable instances.

**Blast radius:** low — affects only `guards list` output.

**Verification:** go test -tags=unit ./internal/cli/...

**Depends on:** Task 3

### Task 5: Show configured script guards with their path

**Behavior:** When the loaded config declares paths under `scripts`, `guards list` prints an additional row for each declared script path, in the order they appear in the config, showing the script path, a script engine label, and the `enabled` status. Script rows appear after the built-in kind rows. Configs without `scripts` and directories without `.guards.yml` produce only the built-in kind rows.

**Acceptance Criteria:**
- [ ] Each path in the config's `scripts` list appears on its own row of the output
- [ ] Every script row includes the full script path as written in the config and status `enabled`
- [ ] Script rows are distinguishable from built-in kind rows (their engine label identifies them as scripts rather than `adapter` or `ast-grep`)
- [ ] A config with an empty or absent `scripts` list produces no script rows
- [ ] `guards list` does not execute the listed scripts and succeeds even when a listed script file does not exist or is not executable

**Affected Files/Modules:**
- `internal/cli/list.go` — append script guard rows from `Settings.Scripts` to the table output
- `internal/cli/list_test.go` — cover multiple script paths, ordering, labels, and absent `scripts` behavior

**Patterns to Follow:**
- `task:3`
- `task:4`

**Testable:** Yes — tests are written in this task.

**Certainty:** high — extends the table rendering from Task 3 with data already parsed onto `Settings.Scripts` in Task 1.

**Blast radius:** low — adds rows to `guards list` output only.

**Verification:** go test -tags=unit ./... (and go build ./cmd/guards)

**Depends on:** Task 4

## Summary
- 5 tasks, ordered from config input (Task 1) and built-in kind catalog (Task 2) to the `list` command's baseline no-config output (Task 3), enabled-state resolution (Task 4), and script guard rows (Task 5). Tasks 1 and 2 are independent of each other; Tasks 3–5 build the user-facing command incrementally.
- Acceptance criteria covered: AC1 (table of all built-in kinds with engine and enabled state) by Tasks 2, 3, 4; AC2 (distinct marking of enabled vs inactive) by Task 4; AC3 (script guards shown with their path) by Tasks 1 and 5; AC4 (all built-in kinds inactive when no `.guards.yml`) by Task 3.
- Standalone sizing rationale: all four acceptance criteria describe the same single command's table output, so they stay in one reviewable unit rather than splitting one output format across intermediate states.
