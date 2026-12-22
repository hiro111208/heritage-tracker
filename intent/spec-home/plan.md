# Plan: spec home

**Status:** Accepted for this change  
**Date:** 2026-12-22  
**Intent:** `intent/spec-home/intent.md`  
**Spec:** `intent/spec-home/spec.md`  
**Source:** AI-native SDLC playbook, Stage 2 Design — Requirements and design

## Overview

Add a per-change folder for `intent.md`, `spec.md`, and `plan.md`. After a human accepts an intent, write a spec. A human accepts the spec before planning or implementation.

## Background

The repository now captures each change as an intent file. Planning still starts as soon as the intent is accepted. There is no committed requirements and design spec, and plans still live in `agents/plans/`.

## Detailed design

- Store each new change as `intent/<slug>/intent.md`, `intent/<slug>/spec.md`, and `intent/<slug>/plan.md`.
- Keep `intent/README.md`, `intent/TEMPLATE.md`, and `intent/SPEC_TEMPLATE.md` at the `intent/` root.
- Add `intent/SPEC_TEMPLATE.md`.
- Add `agents/skills/write-spec.md` so agents write a draft spec from an accepted intent and stop for human acceptance.
- Update `intent/README.md`, `AGENTS.md`, `README.md`, and `docs/development-guide.md` so the chain is intent, spec, then plan.
- Update `REVIEW.md` and `agents/rules/review.md` so review reads the named intent and spec even when those files are already on `main`, and stops if either is missing or not accepted.
- Update `.cursor/agents/requirement-engineer.md` to write `intent/<slug>/intent.md`.
- Update the reviewer agents, `agents/skills/capture-intent.md`, `agents/skills/create-pr.md`, `agents/skills/eng-practices.md`, `agents/skills/tdd.md`, and `agents/skills/sentry-debug-issue.md` to use the folder layout and require an accepted spec.
- Leave existing `intent/intent-home.md` and `agents/plans/` files in place.
- Keep `docs/` baselines authoritative when an intent or spec conflicts with them.

## Test impact

No application behaviour changes. `./scripts/verify.sh` is enough. `--e2e` is not required.

## Out of scope

- Automatic jobs that fire when an intent or spec is accepted
- Retrofitting historical intent and plan files
- Production deploy
- Agent evals
