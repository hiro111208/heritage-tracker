---
paths:
  - .
---

# AI Mutual Review Process

## Timing

- Must be performed once before creating a pull request, using an AI instance separate from the one used for implementation.

- Re-submit for review after addressing P0 or P1 issues.

## Review Criteria

Do not provide the implementation context; pass only the diff (`git diff`) and evaluate based on the following points:

1. Security: Missing authorization, injection vulnerabilities, exposure of sensitive information.
2. Testing: Presence of tests covering the changes, detection of ineffective ("hollow") tests.
3. Design: "One file, one responsibility" principle; verification of functional boundaries (adherence to `architecture.md`).
4. Rule Compliance: Conflicts with relevant rules under `agents/rules/`.

## Issue Priority Classification

- **P0 (Mandatory Fix)**: Security issues, data corruption, functional errors. Blocks merging.

- **P1 (Recommended Fix)**: Potential serious bugs, gaps in test coverage. Can be skipped if there is a valid reason.

- **P2 (Minor)**: Style, naming conventions. Fix if time permits; otherwise, mark as a TODO.

## Completion Criteria

- Pass if there are zero P0 or P1 issues.

- Merging is permitted without fixes if only P2 issues remain.

- If issues cycle repeatedly beyond three rounds, a human must make the final decision.

## Limitations of Static Review

- AI reviews based on diffs cannot catch runtime bugs such as UI layout breakage, infinite loading states with empty data, or incorrect state handling. If UI or runtime behavior is modified, you must ultimately verify the changes by running the application yourself.
