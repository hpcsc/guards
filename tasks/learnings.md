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
