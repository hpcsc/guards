## Contents
1. Task 1: Wire the run command into the CLI
2. Task 2: Resolve the comparison range from flags and positionals
3. Task 3: Run the guard over the resolved range and print findings
4. Task 4: Exit 1 when a finding exists
5. Task 5: Leave a pre-existing violation unreported
6. Task 6: Replace the greeting scaffold with the new run path's usage

## Story Reference
`user-stories/guards.md` §US-001 — the wiring half: `guards --base <ref>` and `guards <from>..<to>` select the comparison range, `guards --exit-code` exits 1 on a finding, and a pre-existing layer violation the branch does not touch produces no finding. Commands are PROPOSAL.md §13; the base resolution is §13's last line.

## Boundaries
**Out of scope:** JSON output, running a single guard by name, and whole-tree analysis; `guards list` and `guards init` (US-004, US-005).
**Deferred:** a richer base fallback (remote default, local default) arrives with the commit-gate story (US-006).

## Codebase Context
`internal/cli/root.go:newCommand` builds the `*cli.Command` with `version` and `update` subcommands. The default action (no subcommand) is where `guards` runs; PROPOSAL.md §13 shows `guards` and its flags as the top-level command. The `internal/config`, `internal/core`, `internal/guard`, and `internal/adapter/golang` packages supply the config, the diff, the guard, and the model. `internal/cli/adapter.go` holds the action adapters. The `internal/greeting` package is the scaffold to remove. Flags are declared as `cli.Flag` values (`internal/cli/update.go:22-33`).

## Tasks

### Task 1: Wire the run command into the CLI

**Behavior:** The root command gains the action that runs guards when invoked with no subcommand, with the flags `--base`, `--exit-code`, and the `from..to` positional accepted.

**Acceptance Criteria:**
- [ ] Running `guards` (no subcommand) reaches the new run action rather than printing the command list
- [ ] `--base <ref>` and a `from..to` positional are both accepted and validated
- [ ] `version` and `update` continue to work as before

**Affected Files/Modules:**
- `internal/cli/root.go` — the run action and its flags
- `internal/cli/root_test.go` — command-shape tests

**Patterns to Follow:**
- `internal/cli/update.go:21-33` — declaring flags on a `*cli.Command`
- `internal/cli/adapter.go` — the action adapters, for the `from..to` positional validation

**Testable:** Yes

**Certainty:** high — the flag and subcommand shape is established in `internal/cli/update.go:21-33`.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** None

### Task 2: Resolve the comparison range from flags and positionals

**Behavior:** From the flags and positionals, the run action resolves a base ref and a head ref: `--base` names the base (head defaults to the working tree), and `from..to` names both.

**Acceptance Criteria:**
- [ ] `--base <ref>` yields base `<ref>` and head the working tree
- [ ] `<from>..<to>` yields base `<from>` and head `<to>`
- [ ] `--base` and `from..to` together is refused as ambiguous

**Affected Files/Modules:**
- `internal/cli/run.go` — the range resolution
- `internal/cli/run_test.go` — range-resolution tests

**Patterns to Follow:**
- `internal/cli/adapter.go:28-37` — two-argument validation for the `from..to` form

**Testable:** Yes

**Certainty:** medium — flags exist, but the two-way range selection (`--base` vs the ranged positional) is a variation no command here models.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** Task 1

### Task 3: Run the guard over the resolved range and print findings

**Behavior:** The run action loads the config, builds the model at base and head through the Go adapter, diffs them, runs the no-import-up guard, and prints each finding with check, file, line, and layers.

**Acceptance Criteria:**
- [ ] A branch whose new import points up the layer list prints a finding naming `no-import-up`, the file, the line, and the two layers
- [ ] A clean branch prints nothing

**Affected Files/Modules:**
- `internal/cli/run.go` — the orchestration from config/model to findings to output
- `internal/cli/run_test.go` — end-to-end run tests over a fixture repository

**Patterns to Follow:**
- `internal/guard/noimportup.go` — the guard and its `Finding`
- `internal/core/diff.go` — the diff

**Testable:** Yes

**Certainty:** low — the first end-to-end orchestration across config, adapter, core, and guard; nothing in the repo wires four packages into one CLI action yet.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** Task 2

### Task 4: Exit 1 when a finding exists

**Behavior:** The run action returns a nonzero result when the guard produced at least one finding, and zero otherwise, honouring `--exit-code`.

**Acceptance Criteria:**
- [ ] With a finding, `guards --exit-code` exits 1
- [ ] With no finding, `guards --exit-code` exits 0

**Affected Files/Modules:**
- `internal/cli/run.go` — the exit translation
- `internal/cli/run_test.go` — exit-code tests

**Patterns to Follow:**
- `internal/cli/root.go:15-23` — `Run` returns the exit code already

**Testable:** Yes

**Certainty:** high — exit-code translation matches `internal/cli/root.go:15-23`.

**Blast radius:** high — the exit code is the commit-gate contract that CI and hooks (US-006) will consume; a wrong zero or one changes whether a commit blocks.

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** Task 3

### Task 5: Leave a pre-existing violation unreported

**Behavior:** A layer violation that exists at both base and head — untouched by the branch — produces no finding, because the diff reports only added facts.

**Acceptance Criteria:**
- [ ] A repository with a violation at base that the branch does not change, run with that base, reports no finding
- [ ] The same violation newly introduced by the branch does report a finding

**Affected Files/Modules:**
- `internal/cli/run_test.go` — the fixture repository exercising pre-existing vs. new violations

**Patterns to Follow:**
- `internal/core/diff.go` — the added-facts guarantee (§6)

**Testable:** Yes

**Certainty:** medium — the diff already guarantees it, but a whole-tool test proving the guarantee end-to-end is a variation nothing exercises yet.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** Task 4

### Task 6: Replace the greeting scaffold with the new run path's usage

**Behavior:** The `internal/greeting` scaffold is removed, and the run path leaves no reference to it.

**Acceptance Criteria:**
- [ ] `internal/greeting` and its test are gone
- [ ] The build succeeds with no reference to `greeting` anywhere

**Affected Files/Modules:**
- `internal/greeting/greeting.go` — removed
- `internal/greeting/greeting_test.go` — removed

**Patterns to Follow:**
- `internal/cli/root.go` — the command list that must not mention `greeting`

**Testable:** No

**Certainty:** high — removal of a scaffold matches the repo's intent for it (story context: "to be replaced/removed as this feature lands").

**Blast radius:** low

**Verification:** `go build ./...` succeeds and the whole-tree test passes

**Depends on:** Task 5

## Summary
- Total tasks: 6
- Ordering is dependency-first: the action shape and range precede the orchestration, the exit code sits on the findings, and the pre-existing-violation guarantee and scaffold removal land last.
- Covers the story criteria "`guards --base <ref>` and `guards <from>..<to>` select the comparison range", "`guards --exit-code` exits 1 when there is at least one finding", and "a pre-existing layer violation that the branch does not touch produces no finding".