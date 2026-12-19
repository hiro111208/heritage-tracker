---
name: eng-practices
description: Before submitting a PR, self-review your `git diff` using the Google Engineering Practices checklist. Use this step after completing the implementation – right before committing, pushing, and opening the PR. Source: https://google.github.io/eng-practices/ (CC BY 3.0)
---

# eng-practices

## 1. Reread the diff

Read through `git diff main...HEAD` as if you were the reviewer.

## 2. Apply the checklist

- Design: Do the changes fit naturally into the system? Is there any over-engineering?

- Functionality: Does it work as intended when used by someone other than the original author? How are edge cases handled?

- Complexity: Can it be simplified any further? Is there any premature generalisation that anticipates the future too soon?

- Tests: Are there tests that adequately cover the changes? Do the tests themselves perform the verification correctly?

- Naming and comments: Do the names express intent? Do the comments explain the "why"?

## 3. Fix it before submitting

Address any issues raised yourself. For points where you are unsure how to proceed, list them under "Review Points" in the PR description and present them to the reviewer.
