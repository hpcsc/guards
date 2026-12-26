## Contents
1. Task 1: Declare convention checks in the config
2. Task 2: Report names that break a forbidden pattern in changed files
3. Task 3: Report files in scope that miss a required pattern
4. Task 4: Run convention checks from the CLI over changed files
5. Task 5: Name the source guideline on each convention finding

## Story Reference
`user-stories/guards.md` §US-003 — As a developer, I want `guards` to run convention checks over the changed files using `ast-grep` rule packs, so that naming rules and required patterns are enforced without a separate linter.

## Boundaries
**Out of scope:** enforcing layer direction or cycles; reading a model; whole-tree convention checks without an explicit changed-file scope from the run.
**Deferred:** `guards init` writing default convention checks (US-004); listing convention checks in the config (US-005); the commit gate wiring (US-006).

## Codebase Context
`internal/config/layers.go` and `internal/config/load.go` parse and validate `.guards.yml` into `config.Layers` and are the only config entry points today; the file is `internal/config/layers.go:21-37` for `Parse` and `internal/config/load.go:12-27` for `Load`. The CLI loads config and runs guards in `internal/cli/run.go:56-123` via `core.NewRunner` and `guard.NoImportUp`, and the root command flags live in `internal/cli/root.go:27-47`. `core.Runner` (`internal/core/runner.go`) and the `core.Guard` type are built around `added []model.Depends` and the model diff, so convention checks need a separate path that works on changed files rather than the model. Findings are `guard.Finding` (`internal/guard/no_import_up.go:8-14`) and are printed as JSON or as a text line in `internal/cli/run.go:90-117`. Tests follow the one-umbrella-per-type style with `testify/require` (see `internal/config/layers_test.go` and `internal/cli/run_test.go`).

## Tasks

### Task 1: Declare convention checks in the config

**Behavior:** A repository can declare `forbid-name` and `require-pattern` checks in `.guards.yml`, each with the data the check needs and the guideline it came from.

**Acceptance Criteria:**
- [ ] A config with a `forbid-name` check yields the check name, pattern, and guideline
- [ ] A config with a `require-pattern` check yields the check name, pattern, scope, and guideline
- [ ] A check missing required data is refused
- [ ] An unknown check kind is refused

**Affected Files/Modules:**
- `internal/config/layers.go` — extend parsed config to carry convention checks
- `internal/config/layers_test.go` — parsing and validation cases for convention checks
- `internal/config/load.go` — load the convention checks alongside layers
- `internal/config/load_test.go` — load coverage for a config that declares convention checks
- `internal/cli/run.go` — keep the existing run path compiling with the loaded config
- `internal/cli/run_test.go` — keep existing run tests aligned with the loaded config

**Patterns to Follow:**
- `internal/config/layers.go:21-83` — parse and validate structure for config data
- `internal/config/layers_test.go:13-120` — table-like subtest style for parse and validate cases

**Testable:** Yes

**Certainty:** medium — parsing and validation follow `internal/config/layers.go:21-83`, but extending the current layers-only config shape to also carry convention checks is a variation the existing code does not cover.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/config/...` passes

**Depends on:** None

### Task 2: Report names that break a forbidden pattern in changed files

**Behavior:** Running a `forbid-name` convention check over a changed file reports a finding for each identifier that matches the forbidden pattern.

**Acceptance Criteria:**
- [ ] A changed file containing an identifier that matches the pattern produces a finding with the file, line, check name, and matching text
- [ ] A changed file with no matching identifier produces no finding
- [ ] A pattern that forbids names beginning with `should`, `may`, or `might` catches an identifier that begins with one of those words

**Affected Files/Modules:**
- `internal/guard/forbid_name.go` — the `forbid-name` convention check
- `internal/guard/forbid_name_test.go` — behavior for matching and non-matching identifiers

**Patterns to Follow:**
- `internal/guard/no_import_up.go:8-45` — finding shape and guard function structure
- `internal/guard/no_import_up_test.go:14-140` — umbrella test grouped by behavior with fresh fixtures per subtest

**Testable:** Yes

**Certainty:** low — this is the first convention check in the repo and the first use of `ast-grep` as an external process; no existing guard or test shows that invocation or result shape.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/...` passes

**Depends on:** Task 1

### Task 3: Report files in scope that miss a required pattern

**Behavior:** Running a `require-pattern` convention check reports a finding for a changed file in scope when the required pattern is absent.

**Acceptance Criteria:**
- [ ] A changed file in scope that lacks the required pattern produces a finding with the file, check name, and the missing pattern
- [ ] A changed file in scope that contains the required pattern produces no finding
- [ ] A changed file outside the scope glob produces no finding
- [ ] A `require-pattern` check for `//go:build unit` with scope `*_test.go` catches a test file missing the build tag

**Affected Files/Modules:**
- `internal/guard/require_pattern.go` — the `require-pattern` convention check
- `internal/guard/require_pattern_test.go` — behavior for missing, present, and out-of-scope files

**Patterns to Follow:**
- `internal/guard/no_import_up.go:8-45` — finding shape and guard function structure
- `internal/guard/no_import_up_test.go:14-140` — umbrella test grouped by behavior

**Testable:** Yes

**Certainty:** medium — the guard shape follows `internal/guard/no_import_up.go:8-45`, but the absent-pattern and scope-glob behavior is a variation no existing guard covers.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/...` passes

**Depends on:** Task 1

### Task 4: Run convention checks from the CLI over changed files

**Behavior:** A run evaluates configured convention checks against the changed files of the selected range and reports their findings alongside the existing guard findings.

**Acceptance Criteria:**
- [ ] Convention checks inspect only changed files for the selected range, not the whole tree
- [ ] A run over a range with a changed file that breaks a convention check reports the finding
- [ ] A run over a range with no convention-breaking changes reports no convention finding

**Affected Files/Modules:**
- `internal/cli/run.go` — resolve changed files for the range and run convention checks
- `internal/cli/run_test.go` — end-to-end run coverage for convention findings over a changed range

**Patterns to Follow:**
- `internal/cli/run.go:56-123` — run orchestration, finding rendering, and exit-code handling
- `internal/cli/run_test.go:166-360` — end-to-end command tests over a temporary git repository

**Testable:** Yes

**Certainty:** medium — the command test shape follows `internal/cli/run_test.go:166-360`, but resolving changed files and running a non-model check beside the model runner is a variation the current run path does not cover.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** Task 2, Task 3

### Task 5: Name the source guideline on each convention finding

**Behavior:** A convention finding names the guideline the rule came from, and the reported output includes that guideline.

**Acceptance Criteria:**
- [ ] A convention finding carries the guideline declared on its check
- [ ] The JSON and text output include the guideline for a convention finding

**Affected Files/Modules:**
- `internal/guard/no_import_up.go` — extend the finding shape to carry a guideline
- `internal/guard/forbid_name.go` — populate the guideline on `forbid-name` findings
- `internal/guard/require_pattern.go` — populate the guideline on `require-pattern` findings
- `internal/cli/run.go` — render the guideline in text and JSON output
- `internal/cli/run_test.go` — output coverage for a finding that cites its guideline

**Patterns to Follow:**
- `internal/guard/no_import_up.go:8-14` — finding field definition
- `internal/cli/run.go:90-117` — JSON and text rendering of findings

**Testable:** Yes

**Certainty:** medium — extending an existing struct and its renderers follows `internal/guard/no_import_up.go:8-14` and `internal/cli/run.go:90-117`, but carrying a guideline field through every existing finding constructor and output path is a cross-cutting variation.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/... ./internal/cli/...` passes

**Depends on:** Task 4

## Summary
- Total tasks: 5
- Ordering: config declaration comes first, the two convention kinds build on it in parallel, the CLI wires them over changed files, then the guideline citation completes the reported finding.
- Covers all US-003 acceptance criteria: `forbid-name` matches, `require-pattern` missing-pattern in scope, the two named examples, changed-files-only scope, and guideline citation on findings.
