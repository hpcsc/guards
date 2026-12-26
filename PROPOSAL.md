# guards: Run the Checks That Settle Without Judgment

`guards` runs the deterministic checks that hold a repository's qualities — its architecture and its conventions — over the changed surface of a branch, and refuses when one breaks. The checks that a person settles by *weighing* stay in review; the checks a program can settle by *looking* move here.

## 1. Problem

Two facts describe the gap this tool closes.

**Qualities are enforced by review, and review is the wrong tool for a deterministic rule.** Most of what a team cares about lives as prose in a guideline file. A reviewer — a person or an agent — reads the prose and forms a judgment. That is probabilistic: two reviewers apply the same guideline differently, and a tired one misses a rule entirely. It also happens only at review time, not as the code is written. Hyper-Agentic Engineering puts the test plainly: *"Where is each quality you care about written down? What fails when one breaks?"* For a quality held only as prose, the honest answer is often *nothing fails* — a review might catch it.

**The one deterministic architectural check has been written from scratch, per project, every time.** A project that cares about layering writes a script that walks its source tree, resolves imports, and refuses a dependency that points up the layer list: a Python script that parses the AST, an Elixir `mix xref` task that holds a layer list as code. Each one is correct for one language and one project's layout, holds the layer list as code, and cannot be reused anywhere else. Every new project re-writes it. The convention checks have the same shape, scattered across ad-hoc linter configs.

`guards` turns that third thing — the per-project script — into one reusable runner, one adapter interface, per-language import resolution, a per-repository place for the layer map, and `ast-grep` for the convention half.

## 2. Goals

- **G1:** One command runs every deterministic check of a repository, over the changed surface of a branch, in one pass.
- **G2:** A repository declares its architecture — its layers and their order — as data, and the tool enforces the direction and the cycles, not a per-project script.
- **G3:** The convention half is per-language rule packs of `ast-grep` rules, so a new language's convention checks are data, not code.
- **G4:** A check that no declarative kind expresses is a per-repository script that the tool runs, so a team's one-off check still has a home.
- **G5:** `guards` runs as a commit gate — a pre-commit hook or a CI job — and exits nonzero on a finding, so a guard blocks the change before review sees it.
- **G6:** The tool names the check and the guideline it came from, so a finding cites a rule at a line, not a bare error.

## 3. Non-Goals for Version 1

- **Judgment checks.** A check that needs a person to say "well, it depends" stays in the guideline and in review. `guards` runs only what decides without judgment.
- **Test-vacuity.** Detecting a test that passes while testing nothing — mutation testing — is a different tool's job ([mutants](https://github.com/hpcsc/mutants)), and out of scope here.
- **Replacing review.** `guards` is the deterministic layer under review, not a substitute for it. Review still catches what no check can.
- **Every language.** Version 1 ships Go. Python and Elixir follow, and their layer checks are already well-trodden.
- **Whole-tree analysis by default.** `guards` checks the changed surface first, with an opt-in for the whole tree.

## 4. Concepts

| Concept | Meaning |
| --- | --- |
| Guard | One deterministic check. It decides without judgment, and it fails when a quality breaks. |
| Kind | What the guard inspects: a *convention*, or an *architecture*. |
| Engine | What runs the guard: `ast-grep` for a convention, a language adapter for an architecture. |
| Home | Where the guard's knowledge lives: the tool, a language adapter or rule pack, or the repository. |
| Finding | One broken guard, with the check, the file, the line, and the guideline it came from. |
| Layer | A named group of folders whose dependencies may point only downward. |

## 5. Two Splits, One Grid

The design rests on two splits that look alike but answer different questions, and the point of this section is to keep them apart.

**Split A — what the guard inspects (its *kind*):**

| Kind | Inspects | Engine |
| --- | --- | --- |
| Convention | the shape of one file: a name, a comment, a test's structure | `ast-grep` (a pattern in one file) |
| Architecture | relationships across files: what imports what, cycles, what is covered | a language adapter (a module graph) |

**Split B — where the guard's knowledge lives (its *home*):**

| Home | Written | Example |
| --- | --- | --- |
| Generic | once, in the tool | the *kind* `no-cycles`, the *kind* `no-import-up` |
| Per-language | once per language | how Go resolves packages vs how Elixir resolves modules |
| Per-repository | per project | the layer map, a project's own naming pattern |

**The two splits are orthogonal, and they complement each other.** Split A chooses the *engine*; Split B chooses the *location*. They cross into a grid:

| | Convention (engine: ast-grep) | Architecture (engine: adapter) |
| --- | --- | --- |
| **Generic** | a `should*`/`may*` name ban; a real-clock wait in a test | the kinds `no-cycles`, `no-import-up` |
| **Per-language** | a type's methods all in one file; the umbrella test | import resolution: Go packages / Elixir `xref` / Python `ast` |
| **Per-repository** | a project's own naming rule | the layer map, the boundary globs |

Where the two splits *appear* to conflict is a correlation, not a definition. "Convention checks are reusable, architecture checks are per-repository" is the common case, not the rule. The resolution: the *kind* is generic and ships in the tool; the *instance* is per-repository and lives in the config. The tool ships the kind `no-import-up`; a repository names its layers in `.guards.yml`. A convention check can also be per-repository — a project's own naming rule is a rule pack entry in that project. Neither split overrides the other: kind decides the engine, home decides the location, and every cell of the grid is reachable.

## 6. The Shape of the Tool

Four layers.

```
guards
├── core                    # the runner: changed surface → each guard → findings → refuse
├── kinds (generic)         # the declarative kinds, parameterized by config
│     no-import-up   no-cycles   covered-symbol   forbid-name   require-pattern
├── language adapters       # build the model at a ref
│     golang  python  elixir  typescript
│     each builds: Snapshot(ref) → a set of facts
└── repository              # .guards.yml + .guards/
      the layer map, the boundary globs, the extra rules, the scripts
```

The core is thin: it resolves the changed files, hands each guard its inputs, collects findings, and exits nonzero on a finding with `--exit-code`. It knows a language only through the `language.Adapter` interface, so the core never changes when a language is added.

**The engines split the way the problem already splits:**

| Half | What runs it | Why |
| --- | --- | --- |
| Convention | `ast-grep` rule packs, per language | a convention is a pattern in one file; a new language's checks are data |
| Architecture | a language adapter | a graph needs whole-program import resolution; `ast-grep` has none |

`ast-grep` needs no adapter — it takes rule packs, and the convention guards run over the git file diff, not the model. The `language.Adapter` interface has one job: build the model at a ref. The diff and the guard evaluation are language-agnostic and live in the core.

### The model and its diff

An architecture guard reads the whole tree and reports the change. The mechanism that keeps those two scopes straight is a model with a diff.

**The adapter builds a model at a ref.** The model is a set of facts:

| Fact | Meaning |
| --- | --- |
| `module(id, layer)` | a module — a package or a file — and its layer, from the config |
| `depends(from, to)` | one module imports or uses another |
| `declares(module, symbol)` | a module declares a symbol — a type or a function |
| `refers(module, symbol)` | a module refers to a symbol |
| `covered(symbol, test)` | a test runs a symbol |

The core asks the adapter for the model at `base` and at `head`. Reading the whole tree is cheap — it is what `go list` does, and what an editor does on every keystroke. It is running the tests of the whole tree that is expensive, and a guard never does that.

**The diff is set difference.** `added = head − base`, `removed = base − head`, computed by the core. The adapter never diffs; it only knows how to read one ref into facts.

**A guard is a rule over `added` facts, reading the whole `head` model for context.** It is never run over the whole tree, so "new" is automatic — a pre-existing violation produces no added fact, so it is never seen.

| Guard | Runs over | Reports |
| --- | --- | --- |
| `no-import-up` | each added `depends(from, to)` | `from` sits in a layer above `to` |
| `no-cycles` | each added `depends(from, to)` | a path exists from `to` back to `from` in `head` |
| `sibling-declarations` | each module with an added or removed fact | its `declares` and `refers` facts form two or more disconnected parts |
| `covered-symbol` | each added `declares(module, symbol)` matching the glob | no `covered(symbol, _)` fact exists |
| `file-named-for-type` | each module with an added or removed fact | its name matches none of its `declares` |

A file whose code changes but whose imports do not adds no `depends` fact, so the edge guards say nothing — correct, the branch added no dependency. Its `declares` and `refers` facts change, so the node guards see it. A guard that needs a fact the model does not carry asks the adapter for a new fact kind; the core's diff does not change.

`covered` is the one fact that is not read from source: it is produced by running the tests once, at head, and only `covered-symbol` consumes it. It is never diffed.

## 7. The Check Kinds

The generic kinds that ship in the tool. Each is parameterized by the repository's config.

| Kind | Engine | What it checks | Needs from the repo |
| --- | --- | --- | --- |
| `no-import-up` | adapter | no file imports a file of a higher layer | the layer map |
| `no-cycles` | adapter | the module graph has no cycle | nothing (module = package/project) |
| `covered-symbol` | adapter | each symbol matching a glob has a test that runs it | a symbol glob |
| `forbid-name` | ast-grep | no name matches a pattern, e.g. `^(should\|may\|might)` | a pattern |
| `require-pattern` | ast-grep | a required pattern is present, e.g. `//go:build unit` | a pattern + scope |
| `file-named-for-type` | adapter | a file's name names one of its declarations | nothing (per language) |
| `sibling-declarations` | adapter | declarations in one file refer to each other | nothing (per language) |
| `package-cohesion` | adapter | a package that declares no types of its own and whose functions operate only on another package's types may belong there | nothing (per language) |

`no-import-up` and `no-cycles` are the two that replace the per-project layer script. `covered-symbol` is the one that answers "does this thing have a test", and it needs the `covered` fact, produced by running the tests — the mapping that [mutants](https://github.com/hpcsc/mutants) already builds. `sibling-declarations` catches a file that is secretly two files, which a person's eye skips but a declaration graph catches. `package-cohesion` catches a package whose functions operate exclusively on types from another package — a package that may not be a package.

A check that no kind expresses is a script in `.guards/scripts/`, run with the changed-file list as arguments, and its stdout or exit code is the finding. This is the escape hatch that keeps a team's one-off check inside the tool.

## 8. The Config

`.guards.yml` at the repository root:

```yaml
layers:
  order: [domain, application, infrastructure]
  map:
    domain:         ["internal/domain/", "internal/model/"]
    application:    ["internal/app/", "internal/http/"]
    infrastructure: ["internal/postgres/", "internal/kafka/"]

checks:
  - no-import-up
  - no-cycles
  - covered-symbol: { glob: "internal/http/handler_*.go" }
  - forbid-name:   { pattern: "^(should|may|might)" }
  - require-pattern: { pattern: "//go:build unit", scope: "*_test.go" }

scripts:
  - .guards/scripts/check-own-conventions
```

The layer map is the one piece that cannot be generic, and it is the whole point of a per-repository home. The `checks` list names kinds; a kind with no argument takes its defaults. The `scripts` list is the escape hatch. A repository adds its own `ast-grep` rules under `.guards/rules/<language>/`, for the convention checks that are this project's alone.

## 9. Wiring Into the Commit Gate

`guards` runs where a team's other deterministic checks run: a pre-commit hook, or a CI job on the branch. A finding exits 1, names the check, the file, the line, and the guideline it cites, and blocks the commit or the merge until the code is fixed.

A guard finding is a defect, not an opinion: fix the code. A genuinely wrong guard is a bug in the rule, fixed in the rule, not worked around — the same contract that keeps a linter from becoming a false-positive tax.

This is the moment the article's test flips from "nothing fails" to "this guard fails": the quality is written in `.guards.yml` or a guideline, and `guards` is what fails when it breaks.

## 10. Language Adapters

| Language | The architecture primitive | Version |
| --- | --- | --- |
| Go | `golang.org/x/tools/go/packages` to load packages and build the import graph | 1 |
| Python | a walk of the `ast` module, resolving imports against a layer map | 2 |
| Elixir | `mix xref`, the compiler's own module-graph tracer | 2 |
| TypeScript / JavaScript | a module graph from the test framework's resolver | later |

The Go adapter proves the pattern. Python and Elixir are ports of checks that teams already write by hand for those languages — the tool just gives them a reusable home.

## 11. Which Guidelines Convert

The convertibility boundary is one question: **does this decide without judgment?** The guidelines below are a worked example, from one project's own guideline files. The same test applies to any team's guidelines.

**Convert now — naming and file (`ast-grep`, cheap):**

| Rule | Source |
| --- | --- |
| `must`/`can`, never `should`/`may`/`might` in names | naming.md §4 |
| no `impl`/`implementation`/`default` file names | go/naming-patterns.md §1 |
| test file named `<file>_test.go` | go §6 |
| file named for the type it declares | go §6 |
| no `util`/`utils`/`base`/`shared` folder | go §8, elixir §Folders |
| `// see TICKET` / `// used by X` comments | comments.md |

**Convert now — architecture (the valuable half, the reason for the tool):**

| Rule | Source | Becomes |
| --- | --- | --- |
| a module depends only on modules lower in the layer list | elixir/project-structure.md | `no-import-up` — the same rule the hand-written `mix xref` task already holds |
| layer direction / no cycles for Go | go/architecture-principles.md §2 | `no-import-up` + `no-cycles` — **the gap** |
| a file whose declarations don't refer to each other is two files | go §7 | `sibling-declarations` |
| a free function only one type uses is a method of that type | go §8 | an adapter kind (call graph) |
| a package whose functions operate only on another package's types may belong there | go §8 | `package-cohesion` |
| an aggregate takes commands, not questions (no exported `Has`/`Is`/`View`) | go §9 | a name pattern on aggregate types |

**Convert now — tests (the one with real cost):**

| Rule | Source | Why it matters |
| --- | --- | --- |
| no real-clock wait (`time.Sleep` outside a fake clock, `require.Eventually` over a long wait, `require.Never`) | go/testing-patterns.md | a test that waits on the real clock is slow on every run and not deterministic |
| every test file carries `//go:build unit` | go test-structure | `require-pattern` |

**Convert now — commits and shell (text, per-project):**

| Rule | Source |
| --- | --- |
| subject in imperative mood, ≤ 50 chars, capital start, no trailing period | git/commits.md §5 |
| no `Co-Authored-By` / `Generated with` line for a tool | git/commits.md §5 |
| top-level flow only between the globals and `main "$@"` | shell/function-structure.md §1 |

## 12. What Does Not Convert

These stay in the guideline and in review, because they need a person to weigh:

| Rule | Source | Why not |
| --- | --- | --- |
| one word for one concept | naming.md §1 | semantic judgment |
| no metaphors | naming.md §3 | judgment |
| a name reads with its receiver | naming.md §6 | judgment |
| a test asserts behavior, not implementation | go/testing-patterns.md | judgment — the mechanical proxy lives in a mutation tool ([mutants](https://github.com/hpcsc/mutants)), not a guard |
| a comment passes the "name the edit" test | comments.md | judgment |

The boundary is the tool's contract. A rule that migrates in the wrong direction costs a false positive that blocks a commit; a rule left as prose gets missed half the time. The test stays: if a regex settles it, it is a guard; if a person must say "it depends", it is a guideline.

## 13. Commands

| Command | Work |
| --- | --- |
| `guards` | Run every guard over the changed surface — HEAD against its base |
| `guards --base <ref>` | Run over the changes between `<ref>` and HEAD |
| `guards <from>..<to>` | Run over the changes between two refs, e.g. `origin/main..HEAD` |
| `guards --all` | Check the whole tree, not only the changed surface |
| `guards --exit-code` | Exit 1 on a finding, for a hook or CI |
| `guards --rule <name>` | Run one guard |
| `guards --json` | Print findings as JSON |
| `guards list` | List the kinds, the guards of this repository, and which engine each runs |
| `guards init` | Write a default `.guards.yml` for the repository |

`guards` resolves the base in the usual way: the flag, then the remote's default branch, then the local default branch.

## 14. Plan

| Phase | Scope |
| --- | --- |
| 1 | The core runner, the Go adapter (the `module` and `depends` facts), the kinds `no-import-up` and `no-cycles`, the ast-grep kinds `forbid-name` and `require-pattern`, the `.guards.yml` config, `guards init` and `guards list`, and a pre-commit or CI gate. |
| 2 | The `covered-symbol` kind (and the `covered` fact, from running the tests), the `sibling-declarations`, `file-named-for-type`, and `package-cohesion` adapter kinds, and the script escape hatch. |
| 3 | The Python and Elixir adapters, then the TypeScript adapter. |

Each phase lands a working tool against a real repository, starting with the Go layer check, so the runner is proven before the adapters multiply.

## 15. Decisions

| ID | Decision | Reason |
| --- | --- | --- |
| D1 | The name is `guards`. | It names what fails when a quality breaks, in the plain word. It sits beside the tools that check code in the same way. `bounds` collides with `boundary`; `rails` is a metaphor; `fitness` is jargon. |
| D2 | The tool is a standalone binary. | It runs in any repository, with no host tool required. A hook or CI job calls it. |
| D3 | The config is `.guards.yml`, and per-repository extras live in `.guards/`. | One file names the architecture and the checks; one folder holds the extras — the rules and the scripts — that are this repository's alone. |
| D4 | The architecture kinds are generic; the layer map is per-repository data. | The kind `no-import-up` ships once; the names and folders of the layers cannot. The tool ships the generic kind, the repository supplies the specific data. |
| D5 | The convention half uses `ast-grep` rule packs; the architecture half uses language adapters. | A convention is a pattern in one file; a graph needs import resolution `ast-grep` does not have. |
| D6 | Version 1 ships Go; Python and Elixir follow as ports of the layer checks teams already write. | The gap is in Go; the other languages' checks are well-trodden and can be ported behind the adapter later. |
| D7 | `guards` runs over the changed surface by default — HEAD against its base, or any two refs — and reports a finding only when a changed file's edit created it (§6). `--all` checks the whole tree. | The changed surface keeps a run fast enough to gate a commit, and it reports new violations only, so a guard on an existing codebase never re-reports what was already broken. That is what makes adoption safe without an allowlist. |
| D8 | A guard finding is a defect, fixed in the code; a wrong guard is a bug, fixed in the rule. | This is what keeps a guard from becoming a false-positive tax that a team learns to bypass. |
| D9 | A guard decides "new" by model-diff: the adapter builds the model at `base` and at `head`, the core diffs the facts, and a guard runs only over the added facts. | Running a guard over the whole tree re-reports pre-existing violations; anchoring to changed files leaves `no-cycles` approximate. Model-diff makes "is it new" exact and uniform across every guard. |
| D10 | `covered-symbol` ships in phase 2, not phase 1. | It is the one guard whose fact — `covered` — is produced by running the tests, not by reading source. Phase 1 proves the runner on the two static-fact kinds that need only the graph; phase 2 adds the one dynamic fact. |
