## Contents
1. Task 1: Parse the layer order and layer map from the config file
2. Task 2: Validate the parsed layers
3. Task 3: Resolve a package path to a layer through the layer map
4. Task 4: Load the config from the repository root
5. Task 5: Ship a config file that declares the layers of the guards repository itself

## Story Reference
`user-stories/guards.md` §US-001 — the config half: `guards` reads `.guards.yml` from the repository root and parses the layer order and the layer map. The design is PROPOSAL.md §8 (the config shape), D3 and D4 (a per-repository `.guards.yml`; the layer map is per-repository data).

## Boundaries
**Out of scope:** the `checks` and `scripts` sections of the config; the Go model and the guard itself; any CLI wiring.
**Deferred:** `checks` (names the kinds a repository enables) and `scripts` (the escape hatch) are parsed by the stories that consume them. `guards init` (US-004) generates a config; this deliverable only reads one.

## Codebase Context
The repo has no config type yet. `go.yaml.in/yaml/v3` is already an indirect dependency (`go.mod:14`) and becomes direct here. The new package is `internal/config`. Tests follow the umbrella-Test convention (`internal/greeting/greeting_test.go`) with `//go:build unit` and `testify/require` (`internal/cli/adapter_test.go`).

## Tasks

### Task 1: Parse the layer order and layer map from the config file

**Behavior:** A `Layers` value holds the layer order as an ordered list of names and the layer map as, for each layer, the list of folder-prefix globs that assign packages to it, unmarshalled from the document in PROPOSAL.md §8.

**Acceptance Criteria:**
- [x] Unmarshalling the example document in PROPOSAL.md §8 produces a `Layers` whose order is `[domain, application, infrastructure]` and whose map holds the three glob lists
- [x] A missing `layers` key is a parse error, not an empty value

**Affected Files/Modules:**
- `internal/config/layers.go` — the `Layers` type and its YAML tags
- `internal/config/layers_test.go` — parsing tests
- `go.mod` — promote `go.yaml.in/yaml/v3` to a direct dependency

**Patterns to Follow:**
- `internal/greeting/greeting_test.go:12-26` — the umbrella test and `t.Run` grouping shape

**Testable:** Yes

**Certainty:** low — the first YAML unmarshalling in the repository, no precedent to point at.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/config/...` passes

**Depends on:** None

### Task 2: Validate the parsed layers

**Behavior:** A `Layers` value that is inconsistent — an empty order, a map key that names no layer in the order, a glob that is not a folder prefix — is refused at load time with a message naming the defect.

**Acceptance Criteria:**
- [x] An empty layer order is refused
- [x] A map key that does not appear in the order is refused
- [x] A layer named in the order that has no entry in the map is refused
- [x] A valid document passes validation

**Affected Files/Modules:**
- `internal/config/layers.go` — the validation rule
- `internal/config/layers_test.go` — validation tests

**Patterns to Follow:**
- `internal/cli/adapter.go:17-26` — the "validate then act, return an error" shape

**Testable:** Yes

**Certainty:** low — first validation logic of a domain type here, though the error-return shape has precedent.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/config/...` passes

**Depends on:** Task 1

### Task 3: Resolve a package path to a layer through the layer map

**Behavior:** Given a package path, a `Layers` value reports the layer whose globs prefix-match it, and reports no layer when no glob matches.

**Acceptance Criteria:**
- [x] A path under a mapped prefix resolves to that prefix's layer
- [x] A path no prefix matches resolves to no layer
- [x] When two prefixes of different layers could match a path, the result is deterministic and one of them

**Affected Files/Modules:**
- `internal/config/layers.go` — the path-to-layer resolution
- `internal/config/layers_test.go` — resolution tests

**Patterns to Follow:**
- `internal/greeting/greeting_test.go:12-26` — behavior-named subtests

**Testable:** Yes

**Certainty:** medium — pure Go string/prefix logic, but no existing path-matching helper in the repo covers glib-path prefix matching.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/config/...` passes

**Depends on:** Task 2

### Task 4: Load the config from the repository root

**Behavior:** A `Load` function reads `.guards.yml` at the repository root, parses it, and validates it, returning the `Layers` value or the parse/validation error.

**Acceptance Criteria:**
- [x] `Load` at a directory containing a valid `.guards.yml` returns that layer declaration
- [x] A directory with no `.guards.yml` is an error naming the missing file
- [x] A malformed `.guards.yml` surfaces the underlying parse error

**Affected Files/Modules:**
- `internal/config/load.go` — the load entry point
- `internal/config/load_test.go` — loading tests over temp directories

**Patterns to Follow:**
- `internal/cli/release/updater.go:53-55` — a constructor taking the inputs it needs

**Testable:** Yes

**Certainty:** medium — file reads exist across the repo (`internal/cli/update.go`), but no precedence for "root of a repository" location exists yet.

**Blast radius:** low

**Verification:** `go test -tags=unit ./internal/config/...` passes

**Depends on:** Task 3

### Task 5: Ship a config file that declares the layers of the guards repository itself

**Behavior:** The guards repository gains a `.guards.yml` whose layer order and map express the layering the repository intends, so the tool can guard its own layer rules from the start.

**Acceptance Criteria:**
- [ ] `.guards.yml` exists at the repository root and parses under Task 4's `Load`
- [ ] Its layer order and map cover the packages the repository currently has and the new `internal/config` package
- [ ] Running the built binary against this config produces no validation error

**Affected Files/Modules:**
- `.guards.yml` — the layer declaration

**Patterns to Follow:**
- `PROPOSAL.md:153-170` — the config shape being expressed

**Testable:** No

**Certainty:** medium — the shape is fixed by §8, but the layering of guards' own packages is a decision this repo has not written down anywhere yet.

**Blast radius:** low

**Verification:** `go run ./cmd/guards` against this repo reports no config error (wiring arrives in a later deliverable; here a manual load suffices)

**Depends on:** Task 4

## Summary
- Total tasks: 5
- Ordering is dependency-first: parse, then validate, then resolve, then load, then the repo's own config.
- Covers the story criterion "reads `.guards.yml` ... and parses the layer order and the layer map", plus the context note "ships a `.guards.yml` in the guards repository itself".