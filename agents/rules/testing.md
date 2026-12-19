---
paths:
  - .
---

# Distinguishing Unit vs. E2E Tests and Prohibiting "Hollowing Out"

## Types and Execution Commands

| Type | Tool | Location | Execution | What is being verified? |
| ---- | ---- | -------- | --------- | ----------------------- |
| Unit |      |          |           |                         |
|      |      |          |           |                         |
| E2E  |      |          |           |                         |
|      |      |          |           |                         |

- Unit test locations should mirror the `src` directory structure.

- E2E tests require seeding data and launching the application before execution (details below).

## Distinguishing Unit vs. E2E Tests

Verify via E2E:

- Successful completion of user flows.

Verify via Unit Tests:

- Pure calculations, formatting, and validation (no external I/O).
- Complex branching logic that is difficult to cover comprehensively in E2E tests.

Delegate to the middle layer (Integration Tests):

- Control flow spanning the database, API routes, and lightweight control logic in Server Actions.
- Scenarios where E2E testing would require excessive mocking or become too tightly coupled to implementation details.

## E2E Seed Data

E2E tests run against a database populated with fixed seed data.

- Consolidate seed data into a single definition file; do not create ad-hoc "magic values" within tests.

- Prepare the minimum necessary data.

- Execution flow.

- Use existing seed data for read-only tests. For tests involving modifications, create dedicated data using fixtures and clean up afterward (modifying shared seed data can break other tests during parallel execution).

## Prohibiting "Hollowing Out" (Weakening Tests)

- Do not mock internal API responses during E2E tests (the purpose of E2E is to verify integration).

- Do not commit code containing `.only` or `.skip`.

- For new tests, confirm the "Red" state (failure) before implementing the solution.

## Test Independence (Supporting Parallel Execution)

- Each test creates its own dedicated data and cleans it up upon completion.

- Tests must not depend on data created by other tests or on the execution order.
