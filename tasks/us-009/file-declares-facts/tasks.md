## Contents
1. Task 1: Record declared symbols as facts in the model
2. Task 2: Compute added and removed facts between snapshots
3. Task 3: Hand fact diffs to guards in the core runner
4. Task 4: Extract declared types and functions from Go syntax
5. Task 5: Emit per-file declaration facts from the Go adapter

## Story Reference
`user-stories/guards.md` §US-009 — As a developer, I want `guards` to flag a file whose name does not match any type or function it declares, so that a reader can find a declaration from its file name.

This change gives the model a `declares` fact for every Go declaration keyed to its file, and lets the core compute the added and removed facts between two snapshots so that guards can inspect files whose declarations changed.

## Boundaries
**Out of scope:** comparing a file's base name against its declared symbols; reporting file-naming findings; applying naming conventions to languages other than Go; reference facts and test-coverage facts.

**Deferred:** reporting a finding when a file's name matches none of its declarations; applying Go's test-file and subject-file naming conventions; exposing the check through `--rule`.

## Codebase Context
`internal/model/model.go:1-45` defines `Module`, `Dep`, `Snapshot`, and `AddedDeps` as the current fact model, with set-difference tests in `internal/model/model_test.go:38-119`. `internal/core/runner.go:11-58` defines `Adapter`, `Guard` as a function taking `added []model.Dep`, and `Runner.Run`, which builds the head snapshot, computes `AddedDeps` against base (or all head deps in whole-tree mode), and invokes each guard. `internal/guard/no_import_up.go:8-48` is the only existing model guard and consumes added dependencies. `internal/adapter/golang/adapter.go:45-86` loads packages with `packages.NeedSyntax`, builds one `model.Module` per package, and derives `model.Dep` facts from imports with module-relative source files; it currently loads packages without test files. `internal/cli/run.go:54-56` registers `core.Guard` implementations in `guardsByName`. Unit tests use `//go:build unit`, one umbrella test per type, grouped subtests, and `testify/require` with fresh fixtures per leaf subtest.

## Tasks

### Task 1: Record declared symbols as facts in the model

**Behavior:** A snapshot records which symbols each file module declares, alongside its module and dependency facts.

**Acceptance Criteria:**
- [x] A declaration fact records the file module, the declared symbol name, the source file, and the line
- [x] Multiple declarations for one file module coexist in a snapshot
- [x] A snapshot with no declarations remains valid for existing dependency checks

**Affected Files/Modules:**
- `internal/model/model.go` — add the declaration fact type and field on `Snapshot`
- `internal/model/model_test.go` — cover declaration facts alongside existing facts

**Patterns to Follow:**
- `internal/model/model.go:1-45`
- `internal/model/model_test.go:11-36`

**Testable:** Yes

**Certainty:** medium — `model.Module` and `model.Dep` establish the fact-struct pattern in `internal/model/model.go:1-23`, but a file-scoped declaration fact is a variation the current model does not cover.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/model/...` passes

**Depends on:** None

### Task 2: Compute added and removed facts between snapshots

**Behavior:** The model can determine which declaration facts were added or removed between a base and a head snapshot, and which file modules changed.

**Acceptance Criteria:**
- [x] A declaration present in head but absent in base is reported as added
- [x] A declaration present in base but absent in head is reported as removed
- [x] A declaration present in both snapshots is reported as neither added nor removed
- [x] The changed file modules are the deduplicated modules of added and removed declaration facts

**Affected Files/Modules:**
- `internal/model/model.go` — add the diff type and declaration diff methods
- `internal/model/model_test.go` — cover added, removed, unchanged, and deduplicated module cases

**Patterns to Follow:**
- `internal/model/model.go:14-45`
- `internal/model/model_test.go:38-119`

**Testable:** Yes

**Certainty:** medium — set-difference diffing follows `internal/model/model.go:14-45`, but applying it to declarations and collecting changed modules is a variation no existing diff method covers.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/model/...` passes

**Depends on:** Task 1

### Task 3: Hand fact diffs to guards in the core runner

**Behavior:** Each guard receives the added and removed facts from the selected range together with the head snapshot, and the existing layer check keeps its behavior.

**Acceptance Criteria:**
- [x] A guard receives added dependencies, added declarations, and removed declarations computed from base and head
- [x] In whole-tree mode a guard receives all head dependencies and declarations as added
- [x] The `no-import-up` guard continues to report added layer violations and nothing else

**Affected Files/Modules:**
- `internal/core/runner.go` — widen the guard contract and compute the fact diff in `Runner.Run`
- `internal/core/runner_test.go` — update guard stubs and cover declaration facts reaching guards
- `internal/guard/no_import_up.go` — read added dependencies from the fact diff
- `internal/guard/no_import_up_test.go` — keep layer check coverage against the new contract
- `internal/cli/run.go` — keep the guard map and run path compiling with the new contract

**Patterns to Follow:**
- `internal/core/runner.go:11-58`
- `internal/core/runner_test.go:14-45`
- `internal/guard/no_import_up.go:8-48`
- `internal/guard/no_import_up_test.go:14-121`

**Testable:** Yes

**Certainty:** medium — `core.Runner.Run` follows `internal/core/runner.go:27-58`, but widening the guard contract from added dependencies to a fact diff changes every existing guard signature.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/core/... ./internal/guard/... ./internal/cli/...` passes

**Depends on:** Task 2

### Task 4: Extract declared types and functions from Go syntax

**Behavior:** The Go adapter reads top-level type and function declarations from each package's syntax trees, including test files.

**Acceptance Criteria:**
- [x] A package with declared types or functions yields one symbol entry for each declaration
- [x] Declarations carry their source file path and line
- [x] Test files in a package contribute their declarations as well as non-test files

**Affected Files/Modules:**
- `internal/adapter/golang/adapter.go` — read declarations from loaded package syntax
- `internal/adapter/golang/adapter_test.go` — cover declaration extraction with a fixture package

**Patterns to Follow:**
- `internal/adapter/golang/adapter.go:45-86`
- `internal/adapter/golang/adapter.go:116-133`
- `internal/adapter/golang/adapter_test.go:169-216`

**Testable:** Yes

**Certainty:** low — `packages.Load` with `NeedSyntax` is configured at `internal/adapter/golang/adapter.go:45-50`, but the adapter has no declaration extraction and loads packages with test files excluded, so no precedent covers either variation.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/adapter/golang/...` passes

**Depends on:** Task 3

### Task 5: Emit per-file declaration facts from the Go adapter

**Behavior:** The Go adapter snapshot includes one declaration fact per declared type or function, keyed to a file module that identifies its file.

**Acceptance Criteria:**
- [ ] Every declared symbol appears in the snapshot's declaration facts with its file module and source position
- [ ] Two files in one package produce distinct file modules for their declarations
- [ ] Existing package modules and dependency facts remain unchanged

**Affected Files/Modules:**
- `internal/adapter/golang/adapter.go` — populate declaration facts on the snapshot
- `internal/adapter/golang/adapter_test.go` — cover file module identity and declaration facts

**Patterns to Follow:**
- `internal/adapter/golang/adapter.go:58-86`
- `internal/adapter/golang/adapter_test.go:20-45`

**Testable:** Yes

**Certainty:** low — file module identity and the emission of declaration facts have no precedent in `internal/adapter/golang/adapter.go:58-86`, which currently emits one module per package.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/adapter/golang/...` passes

**Depends on:** Task 4

## Summary
- Total tasks: 5
- Ordering: model fact representation comes before diffing, the widened guard contract follows the diff, and Go syntax extraction feeds the emitted per-file declaration facts; each step leaves the suite green.
- Covers the fact-diff and `declares` groundwork needed for the `file-named-for-type` guard to inspect each module with an added or removed fact: `declares(module, symbol)` facts for Go files and added/removed fact computation.
