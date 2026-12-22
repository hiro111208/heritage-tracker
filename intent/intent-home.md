# Intent: capture change intent in git

Author: hiro111208
Date: 2026-12-22
Status: accepted

## Problem

Work on Heritage Tracker still starts when someone prompts an agent. The request lives in chat. Later stages have no committed artifact that records what was asked, why, and under which constraints.

## Proposed outcome

Each change starts as a markdown intent file in `intent/`. A human accepts or rejects it. Plans, review, and pull requests can read that file.

## Affected users and systems

- The repository owner, who originates and accepts intent
- Agents that plan, implement, and review changes
- `AGENTS.md`, `REVIEW.md`, `agents/plans/`, and the requirement-engineer subagent

## Constraints

- Keep `docs/product-requirements.md` as the product baseline
- Do not add Claude-only tooling; Cursor and Grok remain the agent runtime
- Do not start the Design-stage `spec.md` play in this change
- Do not commit or merge to `main` except through the existing pull request gate

## Open questions

None for this slice. Spec writing from an accepted intent is a later Design play.
