## Contents
1. Task 1: Print findings as JSON
2. Task 2: Run only the named guard
3. Task 3: Run over the whole tree instead of the changed surface

## Story Reference
`user-stories/guards.md` §US-001 — the reporting-options half: "`guards --json` prints findings as JSON", "`guards --rule no-import-up` runs only that guard", and "`guards --all` runs over the whole tree, not only the changed surface". Commands are PROPOSAL.md §13; D7 governs changed-surface vs whole-tree.

## Boundaries
**Out of scope:** any guard other than `no-import-up` existing yet (`--rule` accepts the one guard that exists); the `guards list` command (US-005) which will enumerate guards.
**Deferred:** more guards arrive with US-002 and US-003, at which point `--rule` names them too; this deliverable only makes the flag select among what exists.

## Codebase Context
The run path lives in `internal/cli/run.go`, printing plain-text findings. `internal/guard` is the only guard. JSON output calls for a finding to serialise. The whole-tree run reuses the guard but skips the diff: §6 says a guard over the whole tree is never run directly for "new" — `--all` instead checks the whole tree's facts directly against the layer rule, not through the added-facts diff (D7).

## Tasks

### Task 1: Print findings as JSON

**Behavior:** With `--json`, the run prints its findings as a JSON document rather than the plain-text lines.

**Acceptance Criteria:**
- [x] `guards --json` with findings prints a JSON document listing each finding's file, line, check name, and layers
- [x] `guards --json` with no findings prints an empty list
- [x] Plain-text output remains the default when `--json` is absent

**Affected Files/Modules:**
- `internal/cli/run.go` — the JSON output branch and the `--json` flag
- `internal/cli/run_test.go` — JSON-output tests
- `internal/guard/noimportup.go` — JSON tags on `Finding`

**Patterns to Follow:**
- `internal/config/layers.go` — YAML field tags as the precedent for serialisation tags

**Testable:** Yes

**Certainty:** low — rendering a structured document to stdout as JSON is entirely new to this repository.

**Blast radius:** high — the JSON output is a contract a CI consumer will parse; changing its shape breaks a consumer outside the repository.

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** None

### Task 2: Run only the named guard

**Behavior:** With `--rule <name>`, the run executes only the guard of that name and reports its findings.

**Acceptance Criteria:**
- [x] `guards --rule no-import-up` runs the no-import-up guard and reports its findings
- [x] `guards --rule <unknown>` is refused with a message naming the unknown guard

**Affected Files/Modules:**
- `internal/cli/run.go` — the `--rule` flag and the guard selection
- `internal/cli/run_test.go` — rule-selection tests

**Patterns to Follow:**
- `internal/guard/noimportup.go` — the guard the selection returns

**Testable:** Yes

**Certainty:** medium — a flag selecting among one candidate is new, though validation of an unrecognised value echoes `version.IsTagged`-style checks.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** None

### Task 3: Run over the whole tree instead of the changed surface

**Behavior:** With `--all`, the run checks the whole tree's facts against the layer rule directly, without the added-facts diff, so an existing violation anywhere is reported.

**Acceptance Criteria:**
- [ ] `guards --all` reports a layer violation present anywhere in the head tree, changed or not
- [ ] `guards --all` on a tree with no violations reports none
- [ ] Without `--all`, an untouched pre-existing violation is still unreported (the changed-surface default is unchanged)

**Affected Files/Modules:**
- `internal/cli/run.go` — the `--all` flag and the whole-tree path
- `internal/cli/run_test.go` — whole-tree tests over the fixture repository

**Patterns to Follow:**
- `internal/guard/noimportup.go` — the guard run directly over head facts instead of the diff

**Testable:** Yes

**Certainty:** low — running the guard directly over whole-tree facts, bypassing the diff, is a path §6 does not itself implement; the repo has one test seam for it and none yet.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/cli/...` passes

**Depends on:** None

## Summary
- Total tasks: 3 — below the 5–7 band deliberately: the three reporting options are three independent, independently-committable behaviors with no dependency on each other, each landing on a run path that already exists.
- Ordering is flat (no interdependencies); they are listed JSON-first as the highest-value contract.
- Covers the story criteria "`guards --json` prints findings as JSON", "`guards --rule no-import-up` runs only that guard", and "`guards --all` runs over the whole tree, not only the changed surface".