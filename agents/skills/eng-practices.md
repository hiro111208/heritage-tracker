---
name: eng-practices
description: Before submitting a PR, self-review the REVIEW.md review set using the Google Engineering Practices checklist. Use this step after completing the implementation – right before committing, pushing, and opening the PR. Source: https://google.github.io/eng-practices/ (CC BY 3.0)
---

# eng-practices

## 1. Reread the diff

Read the review set from `REVIEW.md` as if you were the reviewer: refresh `origin/main` with `git fetch origin main`, stop if that fetch fails, then read the branch diff against current `origin/main` or `main`, `git diff HEAD`, each untracked file in full, and the `intent/<slug>.md` named by the plan. Stop if the plan names no intent, the named file is missing, or `Status` is not `accepted`. If the intent conflicts with `docs/` baselines, stop. The baselines win.

## 2. Apply the checklist

- Design: Do the changes fit naturally into the system? Is there any over-engineering?

- Functionality: Does it work as intended when used by someone other than the original author? How are edge cases handled?

- Complexity: Can it be simplified any further? Is there any premature generalisation that anticipates the future too soon?

- Tests: Are there tests that adequately cover the changes? Do the tests themselves perform the verification correctly?

- Naming and comments: Do the names express intent? Do the comments explain the "why"?

## 3. Fix it before submitting

Address any issues raised yourself. For points where you are unsure how to proceed, list them under "Review Points" in the PR description and present them to the reviewer.
