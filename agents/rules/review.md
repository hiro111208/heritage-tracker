---
paths:
  - .
---

# AI Mutual Review Process

Follow `REVIEW.md`.

## Timing

- Do not commit, push, or merge directly to `main`. Put the change on a branch and open a pull request. If the current branch is `main`, stop.
- Run review on that branch before creating the pull request, using reviewers separate from the implementation session.
- Refresh the base with `git fetch origin main`. If that fetch fails, stop. Then review the full set in `REVIEW.md`: the branch diff against current `origin/main` or `main`, `git diff HEAD`, every untracked file read in full, and the `intent/<slug>/intent.md` and `intent/<slug>/spec.md` named by the plan, even if those files are already on `main`.
- If any reviewed file changes after a passing review, including unstaged tracked edits or a changed named intent or spec, review again before opening or updating the pull request.
- After the pull request is opened, confirm with `gh pr view --json state,headRefOid` that the pull request is open, that local `HEAD` matches `headRefOid`, and that the working tree is clean. If that check fails, stop. Then review the same full set again, plus `gh pr diff`. If `gh pr diff` fails, stop. Review again if later commits, unstaged edits, untracked files, or the named intent or spec change that set.
- Write unresolved P0 and P1 findings on the pull request.
- Re-submit for review after addressing P0 or P1 issues.
- Open the pull request only after every reviewed file is committed and pushed.
- Wait for a passing post-pull-request review gate, a successful merge-time `git fetch origin main`, an up-to-date branch against current `main`, and green CI on the latest pull request commit before asking for human merge. A skipped, missing, cancelled, timed-out, or failed CI run is not green.

## Review Criteria

Do not provide the implementation context; pass only the review set, the plan, and the intent and spec named by the plan, then evaluate based on the following points:

1. Security: Missing authorization, injection vulnerabilities, exposure of sensitive information.
2. Testing: Presence of tests covering the changes, detection of ineffective ("hollow") tests.
3. Design: "One file, one responsibility" principle; verification of functional boundaries (adherence to `architecture.md`).
4. Rule Compliance: Conflicts with relevant rules under `agents/rules/`.
5. Plan Compliance: The diff matches the accepted plan in `intent/<slug>/plan.md`. If no plan exists, stop.
6. Intent Compliance: Read the `intent/<slug>/intent.md` named by the plan in full, even if it is already on `main`. Stop if the plan names no intent, the file is missing, `Status` is not `accepted`, the named files are not in the same `intent/<slug>/` folder, or a named file is a root template. The diff must match that accepted intent. If the intent conflicts with `docs/` baselines, stop. The baselines win.
7. Spec Compliance: Read the `intent/<slug>/spec.md` named by the plan in full, even if it is already on `main`. Stop if the plan names no spec, the file is missing, `Status` is not `accepted`, the spec does not name that folder's `intent.md`, the spec `Date` is earlier than the intent `Date`, or a named file is `intent/SPEC_TEMPLATE.md` or another root template. The diff must match that accepted spec. If the spec conflicts with `docs/` baselines, stop. The baselines win.

## Issue Priority Classification

- **P0 (Mandatory Fix)**: Security issues, data corruption, functional errors. Blocks merging.
- **P1 (Mandatory Fix unless a human records a skip)**: Potential serious bugs, gaps in test coverage. Blocks merging unless a human records a skip reason in the pull request description or a pull request comment.
- **P2 (Minor)**: Style, naming conventions. Fix if time permits; otherwise, mark as a TODO.

## Completion Criteria

- An AI review pass requires that the three reviewers ran and that unresolved P0 or P1 issues are zero. An empty finding list with no reviewer output is not a pass.
- A human may skip a P1 only with a recorded reason. That skip is a human decision, not an AI pass.
- Merging is permitted without fixes if only P2 issues remain.
- AI review does not approve the pull request. A human merges to `main` only after the post-pull-request review gate passes on the latest pull request head, merge-time `git fetch origin main` succeeds, the branch is up to date with current `main`, and CI is green on the latest pull request commit. A skipped, missing, cancelled, timed-out, or failed CI run is not green.
- Unresolved P0 issues still block merge after repeated review cycles.
- If issues cycle repeatedly beyond three rounds, a human must decide remaining P1 and P2 issues. A remaining P1 still needs a recorded skip reason.

## Limitations of Static Review

- AI reviews based on diffs cannot catch runtime bugs such as UI layout breakage, infinite loading states with empty data, or incorrect state handling. If UI or runtime behavior is modified, you must ultimately verify the changes by running the application yourself.
