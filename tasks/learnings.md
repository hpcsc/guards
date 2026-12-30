# Implementation learnings

## fixup-ambiguous-when-tasks-share-a-growing-file
- Type: convention
- Recorded: 2026-12-24
- Observed: us-001-layer-config
- Learning: When a type is built incrementally across tasks that all touch the same file, clerk fixup mark at audit time returns ambiguous because more than one commit in range touches that file. Name the commit that introduced the defect with --onto.
- Apply when: a task list where multiple consecutive tasks affect the same file, and an audit finding on that file needs to be folded into the correct task's commit

## non-testable-task-with-parse-criterion-still-guarded
- Type: convention
- Recorded: 2026-12-24
- Observed: us-001-layer-config
- Learning: A task whose breakdown marks it Testable: No for an architectural judgment criterion (which package belongs in which layer) can still get a guard test for a parse-load criterion that drives the module-under-test's public API. The non-testable label should not block a test for the criterion that is testable.
- Apply when: a task is marked Testable: No but one of its acceptance criteria is a parse-or-load operation through a public API that already has test coverage

## bare-prefix-module-path-is-not-a-boundary
- Type: convention
- Recorded: 2026-12-24
- Observed: task 2 — us-001-model-and-guard
- Learning: strings.HasPrefix(importPath, modulePath) misclassifies sibling modules as internal when the module path is a prefix of another module (e.g. github.com/hpcsc/guards-extra is seen as internal to github.com/hpcsc/guards). Use importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/") to require a path boundary after the module prefix.
- Apply when: code that checks whether an import path belongs to the current Go module by matching the module path as a prefix

## coupled-test-json-round-trips-through-production-type
- Type: recurring-finding
- Recorded: 2026-12-25
- Observed: task 1 — us-001-run-options
- Learning: A test that unmarshals JSON output into the same struct that produced it cannot catch wire-format changes. Assert against map[string]any or a locally-declared struct with its own tags.
- Apply when: adding or testing a JSON output endpoint where the output type has json struct tags

## ast-grep-subprocess-streams-and-batches
- Type: convention
- Recorded: 2026-12-26
- Observed: task 3 — us-003-convention-checks
- Learning: Run ast-grep as one invocation over the whole file list with --json=stream and a json.Decoder, never one process per file or buffered --json output: buffered output allocates every matched identifier (40MB JSON / ~140MB heap on a single 839KB generated file), and a process per file scales as conventions × files.
- Apply when: adding or changing a guard that shells out to ast-grep, or any external process whose output must not be buffered whole

## convention-checks-read-the-head-revision-not-the-working-tree
- Type: convention
- Recorded: 2026-12-26
- Observed: task 4 — us-003-convention-checks
- Learning: Convention checks (and anything running over 'changed files for a range') must read file contents at the range's head revision, not the working tree, when the range is positional (from..to); layer checks build the model at head, so mixing working-tree reads into the same run silently changes or erases findings on a dirty checkout.
- Apply when: wiring a file-content check to a positional git range where the model is built at a specific ref

## file-naming-check-exempts-helper-only-files
- Type: convention
- Recorded: 2026-12-28
- Observed: task 2 — us-009-file-name-guard
- Learning: A file-naming guard should exempt a file that declares functions but no type, because concern-named helper files (adapter.go, root.go) have no primary type to be named for and flagging them is a false positive. When a story says "flag a file whose name matches none of its declared types or functions", read the domain for a concept of a primary declarable thing and narrow to that, rather than flagging helper-only files.
- Apply when: decomposing a file-naming or symbol-naming story where the codebase contains concern-named helper files

## record-shared-model-files-in-task-affected-files
- Type: convention
- Recorded: 2026-12-28
- Observed: task 2 — us-009-file-name-guard
- Learning: When a task's behavior requires a change to a shared model type or its adapter (e.g. adding a discriminator field like Declaration.Kind that a guard reads), list those files in the task's affected_files even though the task's own tests live on the guard's file. Otherwise clerk verify's scattered-task check cannot attribute the commit, and the run-verifier flags under-attributed work.
- Apply when: a task whose acceptance criteria depend on a change to a shared model type, adapter, or catalog that the task also edits

## case-fold-equality-helper-invert-call-mutant-is-equivalent
- Type: recurring-finding
- Recorded: 2026-12-28
- Observed: task 2 — us-009-file-name-guard
- Learning: A normalize/case-fold helper used only for equality comparison (applied to both operands) makes the ToLower↔ToUpper mutant equivalent, because both operands get the same fold. When accepting that mutant, the accurate reason is "both comparison sides are folded", not "the mapping stays injective" — injectivity is false below 'A' in a hand-rolled byte loop.
- Apply when: accepting a LIVED INVERT_CALL mutant on a case-folding or name-normalizing function used for equality

## fixup-mark-untouched-when-fix-is-a-new-file
- Type: convention
- Recorded: 2026-12-30
- Observed: us-005-list-guards
- Learning: clerk fixup mark returns "untouched" (not "ambiguous") for an audit fix that adds a brand-new file, because no commit in range touches that path, and --onto does not help. Fold it manually: commit the new file with git commit --fixup=<target sha>, then clerk fixup replay. Prefer adding the test to a file the target commit already touches instead of a new one.
- Apply when: folding an audit fix that is a brand-new file (a test or helper) into a commit that did not create it

## bidirectional-set-agreement-needs-both-direction-tests
- Type: recurring-finding
- Recorded: 2026-12-30
- Observed: us-005-list-guards
- Learning: When a criterion asserts two registries hold the same set of keys (every convention kind accepted by the checker appears in the catalog, and every catalog ast-grep kind is accepted), a test that walks only one registry proves only one direction. Walk both: enumerate each map's keys and assert membership in the other. A one-direction test passes green when a kind is added to the checker registry but not the catalog, so guards list silently drops it.
- Apply when: testing that a registry, catalog or map and another map hold the same key set, or that two lookups agree

## plan-vocabulary-is-not-code-vocabulary
- Type: convention
- Recorded: 2026-12-30
- Observed: us-005-list-guards
- Learning: Words a task plan uses to describe a concept are not automatically the codebase's word for it, and the guidelines/design audit lens flags a plan word that leaks into a type, field, file or test name as two names for one concept. Name code by the word the surrounding code already uses (Kind/BuiltInKinds), not the plan's title word.
- Apply when: naming a new type, field, file or test from a task plan that describes the concept with its own word
