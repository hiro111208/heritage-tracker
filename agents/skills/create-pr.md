---
name: create-pr
description: Once implementation is complete, draft the PR body—structured into sections for the problem, solution, test results, and review focus areas—obtain approval, and then post it to GitHub. Use this process when asked to "create a PR."
---

# create-pr (Drafting and posting a structured PR)

## 1. Gather diffs and context

- Understand the full scope of changes using `git diff main...HEAD`.

- Review the corresponding plan (in `agents/plans/`) and the AI ​​review results from the implementation phase.

## 2. Draft the PR body

Write the content using the following headings, arranged so a reviewer can understand the context by reading from top to bottom:

- Problem: What this PR solves (background, related issue, and plan).

- Solution: How the code was changed; summarize design decisions and trade-offs in 1–2 lines.

- Tests: Tests added or modified, and local execution results.

- Review Focus: Specific areas requiring attention, scope of impact, and any pending items.

Save the draft in `docs/pr/` and obtain human approval before posting.

## 3. Post the PR

After approval, create the PR using `gh pr create` and provide the drafted body text. Since CI and AI mutual reviews will run automatically, wait for those results before submitting the PR for human review.
