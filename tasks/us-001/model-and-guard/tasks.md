## Contents
1. Task 1: Define the model and its facts
2. Task 2: Load Go packages and emit module facts
3. Task 3: Emit depends facts from imports
4. Task 4: Build the model at a git ref
5. Task 5: Diff two models into added facts
6. Task 6: Implement the no-import-up guard over added depends facts
7. Task 7: Produce a finding that names file, line, check, and layers

## Story Reference
`user-stories/guards.md` §US-001 — the adapter and core half: "the Go adapter builds the model at base and head: module(id, layer) facts for each package and depends(from, to) facts for each import", "the core diffs facts between the two refs and hands each added depends fact to the no-import-up guard", and "when a changed file's new import points to a package in a higher layer, guards reports a finding with the file, the line, the check name, and the layers involved". The fact vocabulary is PROPOSAL.md §6; D5 and D6 govern the Go adapter; D9 governs the model-diff.

## Boundaries
**Out of scope:** the CLI, JSON output, config loading, and the `no-cycles` guard (US-002) which shares the diff and the model.
**Deferred:** `declares`, `refers`, and `covered` facts are added by later stories (US-007, US-008). The diff handles `module` and `depends` only; other fact kinds extend it later.

## Codebase Context
The repo has no model or adapter or core package. `internal/config` supplies `Layers` for the `module` fact's layer. `golang.org/x/tools/go/packages` (§10) loads packages. The diff is set difference (`added = head − base`, §6). The guard is the generic kind `no-import-up` (§7). Tests follow the umbrella convention (`internal/greeting/greeting_test.go`) with `//go:build unit` and `testify/require`.

## Tasks

### Task 1: Define the model and its facts

**Behavior:** A `Model` value is a set of facts, with `module(id, layer)` and `depends(from, to)` as the two fact kinds this deliverable carries.

**Acceptance Criteria:**
- [x] A `Model` can hold module facts and depends facts and report them back unchanged
- [x] A module fact records a package id and an optional layer; a depends fact records a from and a to package id

**Affected Files/Modules:**
- `internal/model/model.go` — the `Model`, `Module`, and `Depends` types
- `internal/model/model_test.go` — fact round-trip tests

**Patterns to Follow:**
- `internal/greeting/greeting.go:8-14` — a small value type with no behaviour beyond its data

**Testable:** Yes

**Certainty:** low — the model and its fact vocabulary are new; PROPOSAL.md §6 names the facts but no code shape exists yet.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/model/...` passes

**Depends on:** None

### Task 2: Load Go packages and emit module facts

**Behavior:** Given a directory and a `Layers` value, the Go adapter loads that tree's packages and produces a module fact for each, with the layer resolved from the layer map.

**Acceptance Criteria:**
- [x] Loading a directory of Go packages produces one module fact per package, its id being the package import path
- [x] A package whose path matches a layer glob carries that layer; one that matches nothing carries no layer

**Affected Files/Modules:**
- `internal/adapter/golang/adapter.go` — package loading and module-fact emission
- `internal/adapter/golang/adapter_test.go` — fixture-based loading tests
- `go.mod` — add `golang.org/x/tools/go/packages`

**Patterns to Follow:**
- `internal/config/layers.go` — the layer resolution the adapter calls

**Testable:** Yes

**Certainty:** low — `golang.org/x/tools/go/packages` is a new dependency this repo has never used.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/adapter/...` passes

**Depends on:** Task 1

### Task 3: Emit depends facts from imports

**Behavior:** For each package's imports, the adapter emits a `depends(from, to)` fact when the imported package is part of the loaded module, and omits external imports.

**Acceptance Criteria:**
- [x] A package importing another package in the same module produces a depends fact from the importer to the import
- [x] An import of a package outside the module produces no depends fact
- [x] A package with no imports produces no depends facts

**Affected Files/Modules:**
- `internal/adapter/golang/adapter.go` — import walking and depends-fact emission
- `internal/adapter/golang/adapter_test.go` — import-graph tests over fixtures

**Patterns to Follow:**
- `task:1` — the depends fact shape

**Testable:** Yes

**Certainty:** low — walking the loaded packages' import graph has no precedent here.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/adapter/...` passes

**Depends on:** Task 2

### Task 4: Build the model at a git ref

**Behavior:** The adapter builds the model of the tree as it exists at a given ref, so a caller can build the model at base and at head.

**Acceptance Criteria:**
- [x] Building at a ref named by the caller returns the model of that ref's tree
- [x] Building defaults to the working tree when no ref is given

**Affected Files/Modules:**
- `internal/adapter/golang/adapter.go` — the ref-to-tree checkout entry point
- `internal/adapter/golang/adapter_test.go` — ref-based fixtures in a temp repo

**Patterns to Follow:**
- `internal/cli/release/updater.go:53-55` — a constructor taking the checkout it reads

**Testable:** Yes

**Certainty:** low — checking out a ref to read its tree is genuinely new here.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/adapter/...` passes

**Depends on:** Task 3

### Task 5: Diff two models into added facts

**Behavior:** Given a base model and a head model, the core produces the added facts — facts present in head and absent in base.

**Acceptance Criteria:**
- [x] A depends fact present in head but absent in base is reported as added
- [x] A depends fact present in both models is not reported
- [x] A depends fact present only in base is not reported

**Affected Files/Modules:**
- `internal/core/diff.go` — the set-difference over facts
- `internal/core/diff_test.go` — diff tests

**Patterns to Follow:**
- `task:1` — the fact shapes being diffed

**Testable:** Yes

**Certainty:** low — set difference over facts is new here, though the semantics are fixed by §6.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/core/...` passes

**Depends on:** Task 1

### Task 6: Implement the no-import-up guard over added depends facts

**Behavior:** The no-import-up guard inspects each added `depends(from, to)` fact and reports a breach when `from` sits in a layer higher than `to`.

**Acceptance Criteria:**
- [x] An added depends fact whose `from` layer is higher than its `to` layer produces a finding
- [x] An added depends fact whose `from` layer is lower than or equal to its `to` layer produces no finding
- [x] An added depends fact where either side has no layer produces no finding (an unmapped package is not judged)

**Affected Files/Modules:**
- `internal/guard/noimportup.go` — the guard
- `internal/guard/noimportup_test.go` — guard tests over layer fixtures

**Patterns to Follow:**
- `internal/config/layers.go` — the layer order the comparison reads

**Testable:** Yes

**Certainty:** low — the first guard in the tool.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/...` passes

**Depends on:** Task 5

### Task 7: Produce a finding that names file, line, check, and layers

**Behavior:** A guard breach becomes a `Finding` carrying the file, the line, the check name `no-import-up`, and the two layers involved.

**Acceptance Criteria:**
- [x] A finding carries a file, a line, a check name of `no-import-up`, and the two layers involved
- [x] The file and line come from the changed file whose new import created the added fact

**Affected Files/Modules:**
- `internal/guard/noimportup.go` — the `Finding` value and its population
- `internal/guard/noimportup_test.go` — finding-content tests

**Patterns to Follow:**
- `task:6` — the guard the finding extends

**Testable:** Yes

**Certainty:** medium — a result record with several fields repeats the shape of `release.Relase`, but a finding's file/line provenance is new.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/guard/...` passes

**Depends on:** Task 6

## Summary
- Total tasks: 7
- Ordering is dependency-first: facts exist before they are loaded, loaded before the import graph is walked, the graph before a ref binds it, the model before the diff, the diff before the guard, the guard before the finding.
- Covers the story criteria "the Go adapter builds the model at base and head: module(id, layer) facts ... and depends(from, to) facts", "the core diffs facts ... and hands each added depends fact to the no-import-up guard", and "reports a finding with the file, the line, the check name, and the layers involved".