---
name: create-pr
description: Once implementation is complete, draft the PR body—structured into sections for the problem, solution, test results, and review focus areas—obtain approval, and then post it to GitHub. Use this process when asked to "create a PR."
---

# create-pr (Drafting and posting a structured PR)

## 1. Gather diffs and context

- Confirm the current branch is not `main`. If it is `main`, stop.

- Refresh the base with `git fetch origin main`. If that fetch fails, stop. Understand the full scope of changes using the review set in `REVIEW.md`: the branch diff against current `origin/main` or `main`, `git diff HEAD`, every untracked file read in full, and the `intent/<slug>/intent.md` and `intent/<slug>/spec.md` named by the plan, even if those files are already on `main`.

- Review the corresponding plan (in `intent/<slug>/plan.md`), the `intent.md` and `spec.md` named by that plan, and the AI review results from `REVIEW.md`. Stop if the intent or spec is missing, either `Status` is not `accepted`, the named files are not in the same `intent/<slug>/` folder, the spec does not name that folder's `intent.md`, the spec `Date` is earlier than the intent `Date`, or a named file is `intent/SPEC_TEMPLATE.md` or another root template. If the intent or spec conflicts with a `docs/` baseline, stop. The baselines win.

## 2. Draft the PR body

Write the content using the following headings, arranged so a reviewer can understand the context by reading from top to bottom:

- Problem: What this PR solves (background, related issue, and plan).

- Solution: How the code was changed; summarize design decisions and trade-offs in 1–2 lines.

- Tests: Tests added or modified, and local execution results.

- Review Focus: Specific areas requiring attention, scope of impact, unresolved P0 or P1 findings, recorded P1 skip reasons, and any pending items.

Save the draft in `docs/pr/` and obtain human approval before posting.

## 3. Post the PR

Do not open the pull request unless the pre-PR `REVIEW.md` pass is done. Commit and push every reviewed file, including previously untracked files, before creating the pull request. Confirm the working tree is clean. After approval, create the PR using `gh pr create` and provide the drafted body text. CI runs on the pull request. AI review does not run automatically; the pre-PR `REVIEW.md` pass must already be done, and the post-PR review of the review set plus the pull request diff must also pass. The review set includes the `intent/<slug>/intent.md` and `intent/<slug>/spec.md` named by the plan, even if those files are already on `main`. Repeat review if later commits, unstaged tracked edits, untracked files, or the named intent or spec change the review set. Write unresolved P0 and P1 findings on the pull request. Wait for that passing review gate on the latest pull request head, a successful merge-time `git fetch origin main`, an up-to-date branch against current `main`, and green CI on the latest pull request commit before asking for a human merge. A skipped, missing, cancelled, timed-out, or failed CI run is not green.
