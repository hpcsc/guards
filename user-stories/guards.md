# guards

**Proposal:** `PROPOSAL.md`

## Overview

`guards` is a standalone binary that runs deterministic checks over the changed surface of a branch and refuses when one breaks. It replaces per-project layer scripts and scattered linter configs with one reusable runner: a repository declares its architecture as data, convention checks are `ast-grep` rule packs, and one command gates every commit. Version 1 ships Go; Python, Elixir, and TypeScript follow.

## Goals

The goals are G1 to G6 in [the proposal](../PROPOSAL.md): one command for all deterministic checks, architecture declared as data, convention checks as data, a script escape hatch, commit-gate integration, and findings that cite the check and the guideline.

## Delivery Order

```mermaid
flowchart LR
    A["US-001<br/>Run no-import-up"]
    B["US-002<br/>Detect cycles"]
    C["US-003<br/>Convention guards"]
    D["US-004<br/>guards init"]
    E["US-005<br/>guards list"]
    F["US-006<br/>Commit-gate"]
    G["US-007<br/>covered-symbol"]
    H["US-008<br/>sibling-decls"]
    I["US-009<br/>file-named-for-type"]
    J["US-010<br/>Script escape hatch"]
    K["US-011<br/>Python adapter"]
    L["US-012<br/>Elixir adapter"]
    M["US-013<br/>TypeScript adapter"]
    N["US-014<br/>package-cohesion"]

    A --> B
    A --> C
    A --> D
    A --> E
    B --> F
    C --> F
    A --> G
    A --> H
    A --> I
    A --> J
    A --> K
    A --> L
    A --> M
    A --> N

    classDef critical fill:#fde68a,stroke:#b45309,stroke-width:2px,color:#1f2937
    class A,B,F critical
```

Everything blocks on the core runner: until one guard runs end-to-end, no other story has anything to wire into. Once it lands, six stories open in parallel.

The shaded chain — runner, then cycle detection, then the commit gate — is the critical path at three deep. Nothing else exceeds three. The runner is the bottleneck: every story depends on it, so it is the one to start.

## User Stories

### US-001: Run a layer-direction check over changed Go files

**Goals:** G1, G2, G6

**Description:** As a developer, I want to run `guards` against my branch and see it refuse when a changed file imports a package from a higher layer, so that a layer violation blocks the commit before review sees it.

**Acceptance Criteria:**
- [ ] `guards` reads `.guards.yml` from the repository root and parses the layer order and the layer map
- [ ] The Go adapter builds the model at `base` and `head`: `module(id, layer)` facts for each package and `depends(from, to)` facts for each import
- [ ] The core diffs facts between the two refs and hands each added `depends` fact to the no-import-up guard
- [ ] When a changed file's new import points to a package in a higher layer, `guards` reports a finding with the file, the line, the check name (`no-import-up`), and the layers involved
- [ ] `guards --exit-code` exits 1 when there is at least one finding
- [ ] `guards --json` prints findings as JSON
- [ ] `guards --base <ref>` and `guards <from>..<to>` select the comparison range
- [ ] `guards --rule no-import-up` runs only that guard
- [ ] `guards --all` runs over the whole tree, not only the changed surface
- [ ] A pre-existing layer violation that the branch does not touch produces no finding

**Context:** The Go adapter uses Go's package-loading toolchain to resolve imports and build the module graph. The model-diff mechanism (§6 of the proposal) keeps "new" exact: a guard sees only added facts, so an existing codebase can adopt guards without an allowlist. The `.guards.yml` layer map uses folder-prefix globs to assign packages to layers. This story also ships a `.guards.yml` in the guards repository itself, so guards guards its own layer rules from the start.

### US-002: Detect import cycles introduced by a change

**Goals:** G1, G2, G6

**Description:** As a developer, I want `guards` to detect when a new import creates a cycle in the module graph, so that I catch the cycle at commit time rather than at build time or in review.

**Acceptance Criteria:**
- [ ] The `no-cycles` guard inspects each added `depends(from, to)` fact
- [ ] For each added dependency, the guard checks whether a path exists from `to` back to `from` in the full `head` model
- [ ] When a cycle is found, the finding names the check (`no-cycles`), the file, the line, and the modules that form the cycle
- [ ] A dependency that does not close a cycle produces no finding
- [ ] The guard works with and without a layer map (cycle detection needs no layer configuration)

**Context:** Cycle detection runs over the full `head` model for context, but only triggers on added `depends` facts — a pre-existing cycle that the branch does not touch is never reported. The check is a path search from the target module back to the source.

**Depends on:** US-001

### US-003: Enforce naming and pattern conventions with ast-grep

**Goals:** G1, G3, G6

**Description:** As a developer, I want `guards` to run convention checks over the changed files using `ast-grep` rule packs, so that naming rules and required patterns are enforced without a separate linter.

**Acceptance Criteria:**
- [ ] The `forbid-name` kind runs an `ast-grep` pattern over each changed file and reports a finding when the pattern matches, with the file, line, check name, and the matching text
- [ ] The `require-pattern` kind runs an `ast-grep` pattern over each file matching a scope glob and reports a finding when the pattern is absent
- [ ] A `forbid-name` check with pattern `^(should|may|might)` catches those words in identifiers
- [ ] A `require-pattern` check with pattern `//go:build unit` and scope `*_test.go` catches test files missing the build tag
- [ ] Convention checks run over the git file diff, not the model — only changed files are inspected
- [ ] The finding cites the check name and the guideline the rule came from

**Context:** `ast-grep` is invoked as an external process with a rule pack. The tool ships a default Go rule pack; a repository adds its own under `.guards/rules/<language>/`. Convention checks do not need the language adapter — they work on the raw file diff.

**Depends on:** US-001

### US-004: Scaffold a default guards configuration

**Goals:** G1, G2

**Description:** As a developer adopting guards in a new repository, I want `guards init` to write a sensible default `.guards.yml` so that I start with working checks instead of a blank file.

**Acceptance Criteria:**
- [ ] `guards init` detects the repository's primary language from the file tree
- [ ] For a Go repository, it writes a `.guards.yml` with a default three-layer map (domain, application, infrastructure), `no-import-up`, `no-cycles`, `forbid-name` with the `should`/`may`/`might` pattern, and `require-pattern` for `//go:build unit`
- [ ] The generated layer map uses common Go folder conventions: `internal/domain/` for domain, `internal/app/` and `internal/http/` for application, `internal/postgres/` and `internal/kafka/` for infrastructure
- [ ] The generated file includes comments explaining each section
- [ ] `guards init` does not overwrite an existing `.guards.yml` unless `--force` is passed
- [ ] The generated config passes validation (all named kinds exist, layer order and map are consistent)

**Context:** The defaults match the example in §8 of the proposal. The layer map is intentionally opinionated — it reflects a common Go layered architecture — and the developer adjusts it to their project's actual structure.

**Depends on:** US-001

### US-005: List the available and configured guards

**Goals:** G1

**Description:** As a developer exploring what guards can do, I want `guards list` to show every kind the tool knows about, which ones are active in this repository, and which engine runs each, so that I understand what is enforced and what is available.

**Acceptance Criteria:**
- [ ] `guards list` prints a table of all built-in kinds with their engine (adapter or ast-grep) and whether each is enabled in the current repository's config
- [ ] Guards enabled in the config are marked distinctly from those available but inactive
- [ ] Script guards from the `scripts` list are shown with their path
- [ ] When run outside a repository with no `.guards.yml`, `guards list` shows all built-in kinds as inactive

**Depends on:** US-001

### US-006: Wire guards into the commit gate

**Goals:** G5

**Description:** As a developer, I want guards to run automatically before every commit and in CI, so that a broken guard blocks the change without me remembering to run it.

**Acceptance Criteria:**
- [ ] A pre-commit hook script is provided that runs `guards --exit-code` against the staged changes
- [ ] The hook blocks the commit when a guard fails, printing the findings to the terminal
- [ ] The hook passes when all guards pass
- [ ] A CI configuration example (GitHub Actions) is provided that runs `guards --exit-code` on the pull request branch
- [ ] The CI job fails when a guard fails and the findings are visible in the CI log
- [ ] Documentation explains how to install the pre-commit hook and the CI job

**Context:** The pre-commit hook runs `guards` with `--base HEAD` so it checks only staged changes, not the whole working tree. The CI job runs `guards origin/main..HEAD` to check the full branch diff. Both use `--exit-code` to translate findings into a nonzero exit.

**Depends on:** US-002, US-003

### US-007: Check that new symbols have test coverage

**Goals:** G1, G6

**Description:** As a developer, I want `guards` to detect when a new exported symbol matching a glob has no test that exercises it, so that untested code does not reach review.

**Acceptance Criteria:**
- [ ] The `covered-symbol` guard inspects each added `declares(module, symbol)` fact whose symbol matches a configured glob
- [ ] The `covered` fact is produced by running the tests once at `head` and mapping each test to the symbols it exercises
- [ ] When a new symbol has no `covered(symbol, _)` fact, the guard reports a finding with the symbol, the file, and the line
- [ ] A symbol that existed before the branch and was already untested produces no finding (only added `declares` facts trigger the check)
- [ ] The `covered` fact collection is a separate step that `covered-symbol` depends on, not something every guard pays for

**Context:** The `covered` fact is the one fact produced by running tests, not by reading source. It is consumed only by `covered-symbol`. The mapping reuses the coverage instrumentation that `mutants` already builds. Because test running is expensive, it happens once at `head`, and the result is cached for the guard.

**Depends on:** US-001

### US-008: Detect files whose declarations form disconnected groups

**Goals:** G1, G6

**Description:** As a developer, I want `guards` to flag a file whose top-level declarations do not refer to each other, so that a file that is secretly two files is caught before it grows further apart.

**Acceptance Criteria:**
- [ ] The `sibling-declarations` guard inspects each module with an added or removed fact
- [ ] The guard builds a reference graph from the module's `declares` and `refers` facts
- [ ] When the graph has two or more disconnected components, the guard reports a finding naming the file and the disconnected symbols
- [ ] A file whose declarations all form one connected component produces no finding
- [ ] The guard works for Go packages (each file in the package is a separate module for this check's purposes)

**Context:** A file with two disconnected declaration groups is a file that does two unrelated things. The compiler does not catch this because both groups are valid in the same package. The guard catches it before a reviewer's eye skips over it.

**Depends on:** US-001

### US-009: Check that a file's name matches one of its declarations

**Goals:** G1, G6

**Description:** As a developer, I want `guards` to flag a file whose name does not match any type or function it declares, so that a reader can find a declaration from its file name.

**Acceptance Criteria:**
- [ ] The `file-named-for-type` guard inspects each module with an added or removed fact
- [ ] The guard compares the file's base name (without extension) against the names of its declared symbols
- [ ] When no declared symbol's name matches the file name (case-insensitive, with Go's `_test` suffix stripped for test files), the guard reports a finding
- [ ] A file that declares a matching symbol, or a file with no declarations, produces no finding
- [ ] The guard respects per-language conventions: Go files are named for the primary type, test files match their subject file

**Depends on:** US-001

### US-010: Run a repository's own check script

**Goals:** G1, G4, G6

**Description:** As a developer with a one-off check that no declarative kind covers, I want to write a script in `.guards/scripts/` and have `guards` run it alongside the built-in guards, so that my team's unique check still lives inside the tool.

**Acceptance Criteria:**
- [ ] `guards` runs each script listed in the `scripts` section of `.guards.yml`
- [ ] Each script receives the list of changed files as command-line arguments
- [ ] A script that exits nonzero produces a finding; its stdout is included as the finding's detail
- [ ] A script that exits zero produces no finding
- [ ] A script that cannot be executed (missing, not executable) produces an error, not a guard finding
- [ ] Script findings are reported alongside built-in guard findings, with the script path as the check name

**Context:** This is the escape hatch from §7 of the proposal. A script might check commit-message format, enforce shell function structure, or verify a custom license header — anything a team needs that does not fit the declarative kinds.

**Depends on:** US-001

### US-011: Run guards on Python codebases

**Goals:** G1, G2, G6

**Description:** As a Python developer, I want `guards` to enforce layer rules and convention checks on my Python project, so that I get the same commit-gate experience as Go projects.

**Acceptance Criteria:**
- [ ] The Python adapter builds the model at a ref: `module` facts from Python files and packages, and `depends` facts from import statements
- [ ] The layer map in `.guards.yml` accepts Python module paths (dotted or filesystem) as layer boundaries
- [ ] `no-import-up` and `no-cycles` work against the Python module graph
- [ ] A default Python rule pack ships with `forbid-name` patterns for common Python anti-patterns
- [ ] `guards init` detects a Python repository and writes a Python-appropriate `.guards.yml`
- [ ] Convention guards (`forbid-name`, `require-pattern`) work on Python files without changes to the core

**Context:** The Python adapter walks the AST with the `ast` standard-library module, resolving imports against the layer map. This ports the hand-written layer script that Python teams already write, into the generic `no-import-up` kind.

**Depends on:** US-001

### US-012: Run guards on Elixir codebases

**Goals:** G1, G2, G6

**Description:** As an Elixir developer, I want `guards` to enforce layer rules and convention checks on my Elixir project, so that `guards` replaces the hand-written `mix xref` task I maintain today.

**Acceptance Criteria:**
- [ ] The Elixir adapter builds the model at a ref using `mix xref` to produce `module` and `depends` facts
- [ ] The layer map in `.guards.yml` accepts Elixir module name prefixes as layer boundaries
- [ ] `no-import-up` and `no-cycles` work against the Elixir module graph
- [ ] A default Elixir rule pack ships with convention patterns (no `should`/`may` in function names, no `util` modules)
- [ ] `guards init` detects an Elixir repository and writes an Elixir-appropriate `.guards.yml`
- [ ] Convention guards work on `.ex` and `.exs` files without changes to the core

**Context:** Elixir projects that enforce layering already write a `mix xref` task with a hard-coded layer list. The Elixir adapter lets them replace that task with a declarative layer map in `.guards.yml` and the generic `no-import-up` kind.

**Depends on:** US-001

### US-013: Run guards on TypeScript codebases

**Goals:** G1, G2, G6

**Description:** As a TypeScript developer, I want `guards` to enforce layer rules and convention checks on my TypeScript project, so that architecture rules are enforced uniformly across the languages in my organization.

**Acceptance Criteria:**
- [ ] The TypeScript adapter builds the model at a ref: `module` facts from source files and `depends` facts from import statements
- [ ] The adapter resolves imports using the project's `tsconfig.json` path mappings
- [ ] The layer map in `.guards.yml` accepts filesystem paths relative to the project root as layer boundaries
- [ ] `no-import-up` and `no-cycles` work against the TypeScript module graph
- [ ] A default TypeScript rule pack ships with convention patterns
- [ ] `guards init` detects a TypeScript repository and writes a TypeScript-appropriate `.guards.yml`

**Context:** The TypeScript adapter resolves imports through the project's own module resolution (respecting path aliases, barrel files, and `package.json` exports). This is the third language adapter, after Go, Python, and Elixir have proven the pattern.

**Depends on:** US-001

### US-014: Detect packages whose functions operate only on another package's types

**Goals:** G1, G6

**Description:** As a developer, I want `guards` to flag a package that declares no types of its own and whose functions operate exclusively on types from another package, so that a package whose operations belong somewhere else is caught before it becomes a fixture.

**Acceptance Criteria:**
- [ ] The `package-cohesion` guard inspects each module with an added or removed fact
- [ ] The guard checks the module's `declares` and `refers` facts: when a module declares no types and every function it declares operates only on types from a single other module, the guard reports a finding naming both modules
- [ ] A module that declares its own types produces no finding
- [ ] A module whose functions use types from multiple other modules produces no finding (it's glue, not misplaced operations)
- [ ] The finding cites the check name (`package-cohesion`), the file, and the two modules involved

**Context:** A package like `internal/core` whose sole function is `AddedDepends(base, head Model) []Depends` — parameters and return type all from `model` — is a package that may not be a package. The guard reports the observation; the team decides whether to act. The same contract as every other guard: deterministic observation, not judgment.

**Depends on:** US-007, US-008

## Non-Goals

- No judgment checks — a rule that needs a person to say "it depends" stays in the guideline and in review
- No test-vacuity detection — mutation testing belongs to `mutants`, not guards
- No replacement for code review — guards is the deterministic layer under review
- No whole-tree analysis by default — changed-surface is the default; `--all` is opt-in
- No language beyond Go, Python, Elixir, and TypeScript in this vision

## Open Questions

- Should `guards init` accept a `--language` flag to override auto-detection when a repository contains multiple languages?
- What should the default layer map look like for a monorepo with multiple languages — one `.guards.yml` per language directory, or a single root config with language-specific layer maps?
- Should `covered-symbol` reuse the coverage format of `go test -cover` directly, or does it need a separate instrumentation pass?
- Should the script escape hatch support a timeout per script, to prevent a misbehaving script from blocking a commit indefinitely?