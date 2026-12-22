# Plan: pull request review gate

**Status:** Accepted for this change  
**Date:** 2026-12-21  
**Source:** AI-native SDLC playbook, Stage 5 Deploy — AI in the PR review loop

## Overview

Put every change to `main` behind a pull request. Review that pull request with `REVIEW.md` and the existing reviewer subagents. A human still approves the merge.

## Background

The repository already has review rules and reviewer agents, but every commit so far has landed directly on `main`. There have been no pull requests. CI now runs on pull requests and on pushes to `main`.

## Detailed design

- Add `REVIEW.md` at the repo root as the review policy.
- Update `agents/rules/review.md` so review follows `REVIEW.md` and happens on the pull request diff.
- Update `AGENTS.md`, `README.md`, and `docs/development-guide.md` so the default path is branch → verify → review → pull request → human merge.
- Update reviewer agents to read `REVIEW.md` and to review the branch diff against current `origin/main` or `main`, `git diff HEAD`, every untracked file read in full, and the pull request diff after a pull request exists.
- Update `agents/skills/create-pr.md` and `agents/skills/eng-practices.md` so PR drafting and self-review use the same review set and do not claim that AI review runs automatically.
- Keep CI as the deterministic check. Do not add Claude Code Action, managed Code Review, or deploy automation in this change.
- Do not change GitHub branch protection from this repo change. Document the recommended settings: require a pull request before merging to `main`, require approving reviews, dismiss stale approvals when new commits are pushed, require the `backend`, `frontend`, and `e2e` CI checks to pass, require the branch to be up to date with `main`, and do not allow bypassing those protections.

## Test impact

No application behaviour changes. `./scripts/verify.sh` is enough. `--e2e` is not required.

## Out of scope

- Production deploy
- Agent evals
- Auto-merge
- Changing GitHub repository settings
