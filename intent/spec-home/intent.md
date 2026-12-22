# Intent: write a spec from an accepted intent

Author: hiro111208
Date: 2026-12-22
Status: accepted

## Problem

Proceed to the next playbook adoption. An accepted intent now starts planning, but there is still no committed requirements and design spec between intent and plan. Later stages cannot read what was decided, which open questions were answered, or which policy concerns were flagged.

## Proposed outcome

After a human accepts an intent, the agent writes a requirements and design spec from that intent. A human reviews and accepts the spec before planning or implementation. The spec is versioned in git next to the intent.

## Affected users and systems

- The repository owner, who accepts intent and spec
- Agents that design, plan, implement, and review changes
- `intent/`, `AGENTS.md`, `REVIEW.md`, `agents/plans/`, and the requirement-engineer subagent

## Constraints

- Keep `docs/product-requirements.md`, `docs/architecture.md`, `docs/database.md`, `docs/openapi.yaml`, and `docs/testing-strategy.md` as the baselines. The baselines win.
- Do not add Claude-only tooling. Cursor and Grok remain the agent runtime.
- Apply existing repo rules and skills as the policy constraints while writing the spec.
- Do not commit or merge to `main` except through the existing pull request gate.
- Keep the English-only product UI and existing auth rules unchanged.

## Open questions

- Where should the spec file live: beside the intent, or in a separate folder?
- Should process-only changes also require a spec, or only product changes?
- Should this slice write a spec for itself, or only add the spec home and workflow?
- Automatic jobs that fire when an intent is accepted stay out of scope unless you want them in this slice.
