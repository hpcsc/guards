## Contents
1. Task 1: Select changed file modules from the fact diff
2. Task 2: Compare file base names against declared symbol names
3. Task 3: Apply Go test-file and subject-file naming conventions
4. Task 4: Register and render the guard in the CLI
5. Task 5: Verify behavior over a git diff range

## Story Reference
`user-stories/guards.md` §US-009 — As a developer, I want `guards` to flag a file whose name does not match any type or function it declares, so that a reader can find a declaration from its file name.

This change reports a finding when a changed file's base name matches none of its declared symbols, using case-insensitive comparison and Go's convention that test files are named for their subject file. For Go, a non-test file `<base>.go` is satisfied by a type or function named `<base>` declared in that file; a test file `<base>_test.go` compares `<base>` against its own declarations and against the declarations of its subject file `<base>.go` in the head snapshot. A file with no declarations produces no finding, and so does a file that declares functions but no type — such a file is a collection of helpers with no primary type to be named for, and the check does not claim jurisdiction over it. The check is opt-in: a repository enables it through a `checks` list in `.guards.yml` or requests it with `--rule file-named-for-type`, so this repository's `guards --all --exit-code` CI self-check stays green.

## Boundaries
**Out of scope:** producing declaration facts or fact diffs; checking files whose declarations did not change; enforcing forbidden identifier words or required file patterns; comment and license-header rules; enabling `file-named-for-type` in this repository's own `.guards.yml`.

**Deferred:** per-repository exceptions to the file-naming rule; applying the same rule to languages other than Go; naming the source guideline on file-naming findings.

## Codebase Context
The model now carries `declares` facts keyed to file modules, and `core.Guard` receives a fact diff (added dependencies, added declarations, removed declarations) together with the head snapshot; the Go adapter emits one declaration per declared type or function, including test files. `internal/guard/no_import_up.go:8-48` defines `guard.Finding` and the existing guard shape; `internal/guard/no_import_up_test.go:14-121` shows the umbrella test style. `internal/cli/run.go:54-56` maps guard names to `core.Guard` values, and `internal/cli/run.go:126-140` renders findings as text or JSON, with the default branch currently describing an import-up violation. End-to-end command tests over a temporary git repository live in `internal/cli/run_test.go:230-320`; fixture Go modules for adapter behavior live in `internal/adapter/golang/adapter_test.go:169-225`. Unit tests use `//go:build unit`, grouped subtests, `testify/require`, and fresh fixtures per leaf subtest.

## Tasks

### Task 1: Select changed file modules from the fact diff

**Behavior:** The guard examines every file module with an added or removed declaration fact and ignores modules whose declarations did not change or that declare nothing at head.

**Acceptance Criteria:**
- [x] A file module with an added or removed declaration fact is inspected once
- [x] A file module with no changed declaration facts is not inspected
- [x] A file module with no declarations in the head snapshot produces no finding

**Affected Files/Modules:**
- `internal/guard/file_named_for_type.go` — the file-naming guard and its changed-module selection
- `internal/guard/file_named_for_type_test.go` — changed-module selection cases

**Patterns to Follow:**
- `internal/guard/no_import_up.go:14-48`
- `internal/guard/no_import_up_test.go:14-121`

**Testable:** Yes

**Certainty:** medium — guard iteration follows `internal/guard/no_import_up.go:14-48`, but selecting file modules from added and removed declaration facts is a variation no existing guard covers.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/...` passes

**Depends on:** None

### Task 2: Compare file base names against declared symbol names

**Behavior:** A changed file with declarations produces a finding when none of its declared symbols matches the file's base name case-insensitively; a file that declares functions but no type produces no finding.

**Acceptance Criteria:**
- [x] A file declaring a type or function whose name matches its base name case-insensitively produces no finding
- [x] A file whose declared symbols all have other names produces a finding with the file, line, and check name
- [x] A file that declares functions but no type produces no finding, even when a function matches the base name
- [x] Case differences between the base name and the declared symbol are ignored
- [x] The comparison uses the base name without its extension

**Affected Files/Modules:**
- `internal/guard/file_named_for_type.go` — base-name extraction, case-insensitive comparison, and finding construction
- `internal/guard/file_named_for_type_test.go` — matching and non-matching declaration cases

**Patterns to Follow:**
- `internal/guard/no_import_up.go:8-48`
- `internal/guard/no_import_up_test.go:14-121`

**Testable:** Yes

**Certainty:** medium — finding construction follows `internal/guard/no_import_up.go:8-48`, but base-name extraction and case-insensitive matching have no precedent among existing guards.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/...` passes

**Depends on:** Task 1

### Task 3: Apply Go test-file and subject-file naming conventions

**Behavior:** Go test files strip the `_test` suffix before matching and may match declarations in their subject file, so a test file named for its subject produces no finding.

**Acceptance Criteria:**
- [x] A Go test file compares its base name with the `_test` suffix removed
- [x] `foo_test.go` whose subject `foo.go` declares a matching symbol produces no finding even when the test file declares only test functions
- [x] `foo_test.go` whose own declarations match `foo` produces no finding when no subject file is present
- [x] `bar_test.go` with neither a matching declaration of its own nor a matching declaration in `bar.go` produces a finding
- [x] A non-test Go file is matched against its own declarations only

**Affected Files/Modules:**
- `internal/guard/file_named_for_type.go` — Go test suffix handling and subject-file lookup in the head snapshot
- `internal/guard/file_named_for_type_test.go` — test-file and subject-file cases

**Patterns to Follow:**
- `internal/guard/no_import_up.go:14-48`
- `internal/guard/no_import_up_test.go:14-121`

**Testable:** Yes

**Certainty:** low — no existing guard encodes Go's `_test` suffix or the relationship between a test file and its subject file.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/...` passes

**Depends on:** Task 2

### Task 4: Register and render the opt-in guard in the CLI

**Behavior:** A repository enables `file-named-for-type` through a `checks` list in `.guards.yml` or `--rule file-named-for-type`; when enabled, its findings are rendered as text and JSON without being described as layer violations.

**Acceptance Criteria:**
- [ ] `--rule file-named-for-type` runs only the file-naming check, without a config entry
- [ ] A config with `checks: [file-named-for-type]` enables the check on a run without `--rule`, alongside existing guards
- [ ] A config without that entry does not enable the check on a run without `--rule`
- [ ] Text output describes the naming violation with the file, line, and check name; JSON output carries the same finding fields

**Affected Files/Modules:**
- `internal/config/layers.go`, `internal/config/load.go`, `internal/config/layers_test.go`, `internal/config/load_test.go` — parse, validate, and load the optional `checks` list
- `internal/cli/run.go` — resolve configured checks against `guardsByName`, register the guard, and render its finding
- `internal/cli/run_test.go` — command coverage for config-gated and `--rule` selection and rendering

**Patterns to Follow:**
- `internal/config/layers.go:30-55`
- `internal/cli/run.go:54-56`
- `internal/cli/run.go:126-140`
- `internal/cli/run_test.go:115-165`

**Testable:** Yes

**Certainty:** medium — config parsing and guard registration follow `internal/config/layers.go:30-55` and `internal/cli/run.go:54-56`, but config-gated guard selection and a finding kind that is neither an import nor a convention match are variations the current code does not cover.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/config/... ./internal/cli/...` passes

**Depends on:** Task 3

### Task 5: Verify behavior over a git diff range

**Behavior:** Running `guards` with the check enabled against a comparison range reports newly broken file naming and ignores untouched pre-existing violations.

**Acceptance Criteria:**
- [ ] Adding a Go file whose name matches none of its declarations produces a finding
- [ ] Removing a declaration so that a changed file's name no longer matches produces a finding
- [ ] A pre-existing mismatched file untouched by the range produces no finding
- [ ] Whole-tree mode with the check enabled reports mismatched files across the tree

**Affected Files/Modules:**
- `internal/cli/run_test.go` — end-to-end range and whole-tree coverage for the guard

**Patterns to Follow:**
- `internal/cli/run_test.go:230-320`
- `internal/adapter/golang/adapter_test.go:169-225`

**Testable:** Yes

**Certainty:** medium — end-to-end command tests over a temporary git repository follow `internal/cli/run_test.go:230`, but declaration-fact diffs over a range have no existing end-to-end coverage.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** Task 4

## Summary
- Total tasks: 5
- Ordering: changed-module selection precedes symbol comparison, Go test-file conventions build on the comparison, config-gated CLI registration makes findings observable, and range coverage verifies the changed-surface contract.
- Covers all five US-009 acceptance criteria for the guard: inspecting modules with added or removed facts, comparing the base name against declared symbols, reporting a finding when none match (case-insensitive, `_test` suffix stripped), exempting matching or declaration-free files, and applying Go primary-type and test-subject conventions.

## Narrowing note

The guard reports a finding only for a file that declares at least one `type` and whose base name matches no declared symbol (type or function). A file that declares functions but no type is treated as a collection of helpers with no primary type to name it for, and is not reported. This keeps the guard from false-positiving concern-named helper files (e.g. `adapter.go`, `root.go`) while still catching a file that was clearly meant to be named for a type but got a different name.
