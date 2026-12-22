# Plan: intent home

**Status:** Accepted for this change  
**Date:** 2026-12-22  
**Intent:** `intent/intent-home.md`  
**Source:** AI-native SDLC playbook, Stage 1 Plan — Capture as intent.md

## Overview

Add a version-controlled intent home so each change starts as a committed proto-spec. A human accepts the intent before planning and implementation.

## Background

The repository already has product docs, plans, `AGENTS.md`, and a pull request review gate. New work still begins in chat. There is no `intent/` folder or intent template.

## Detailed design

- Add `intent/README.md` and `intent/TEMPLATE.md`.
- Add `intent/intent-home.md` as the accepted intent for this change.
- Add `agents/skills/capture-intent.md` so agents interview, write, and stop for human acceptance.
- Update `AGENTS.md`, `README.md`, and `docs/development-guide.md` so new work starts from an accepted intent.
- Update `REVIEW.md` and `agents/rules/review.md` so review reads the named intent even when that file is already on `main`, and stops if the intent is missing or not accepted.
- Update `.cursor/agents/requirement-engineer.md` to write `intent/<slug>.md` instead of `docs/requirements/`.
- Update the reviewer agents, `agents/skills/create-pr.md`, and `agents/skills/eng-practices.md` to read the intent named by the plan.
- Keep `docs/` baselines authoritative when an intent conflicts with them.

## Test impact

No application behaviour changes. `./scripts/verify.sh` is enough. `--e2e` is not required.

## Out of scope

- Design-stage `spec.md`
- Automatic jobs that fire when an intent is accepted
- Production deploy
- Agent evals
