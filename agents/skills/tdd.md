---
name: tdd
description: Implement feature additions and bug fixes using Test-Driven Development. Iterate through the test list one item at a time, cycling through Red, minimal Green, and Refactor. Use this approach when the user specifies TDD, test-driven development, or the Red-Green-Refactor cycle; do not use it for requests that only involve retrofitting tests.
---

# tdd

## 0. Starting conditions

- Read the rule file (testing.md and the one corresponding to the changed path).

- Read the plan at `intent/<slug>/plan.md`. Stop if the plan is missing or lives anywhere else. Read the `intent/<slug>/intent.md` and `intent/<slug>/spec.md` named by the plan in full. Stop if those files are not in the same `intent/<slug>/` folder as the plan, the spec does not name that folder's `intent.md`, or the spec `Date` is earlier than the intent `Date`. Base expected behaviour on that accepted intent, the accepted spec, the `docs/` baselines, and the plan; do not treat the implementation code as the definitive standard. Stop if the named intent or spec is missing or either `Status` is not `accepted`. If the intent or spec conflicts with a `docs/` baseline, stop. The baselines win.

- If the expected result is ambiguous or the specifications and implementation are inconsistent, do not write tests based on assumptions; instead, halt the process and report the issue.

## 1. Create a test list

List the observable behaviors (happy path, boundary values—both sides, error cases, and regression of existing behaviour).
Do not write test code for every item upfront. Select only the single item that advances the design by the smallest increment.

## 2. Red (Measure the failure)

Write the test for the selected item and execute only that test to confirm it fails.
Ensure the failure is caused by the unimplemented behaviour (a compilation error does not count as "Red").
If it passes immediately, determine whether it was already implemented or if the assertion is too weak.

## 3. Green (Minimal implementation)

Write only the implementation necessary to make that single item pass. Returning hardcoded values, adding test-specific branches, removing assertions, or skipping tests do not constitute a "minimal implementation." If the same failure occurs twice, review your premises and design rather than simply trying again.

## 4. Refactor (Reorganize while keeping the tests passing)

Perform this only when the state is "Green," and run the tests after every change.

## 5. Iterate until the test list is empty

Add any new scenarios discovered during the process to the list. Upon completion, report by mapping every item on the test list to its corresponding implemented test. Do not use passing tests alone as proof of completion.
