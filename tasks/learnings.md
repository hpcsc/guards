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
