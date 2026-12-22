# Spec: write a spec from an accepted intent

Intent: `intent/spec-home/intent.md`
Date: 2026-12-22
Status: accepted

## Problem

An accepted intent currently starts planning. There is no committed requirements and design spec between intent and plan, so later stages cannot read what was decided, which open questions were answered, or which policy concerns were flagged.

## Requirements

- After a human accepts an intent, write a requirements and design spec from that intent.
- A human accepts the spec before planning or implementation.
- Keep the spec in git next to the intent.
- Apply `docs/` baselines, `agents/rules/`, and existing skills as constraints while writing the spec.
- If the spec conflicts with a `docs/` baseline, stop. The baselines win.
- Do not plan or implement unless the named spec `Status` is `accepted`.
- Review reads the named spec even when that file is already on `main`.
- Do not add Claude-only tooling. Cursor and Grok remain the agent runtime.
- Keep the existing pull request gate, English-only UI, and auth rules unchanged.

## Design

- Store each change as one folder: `intent/<slug>/intent.md`, `intent/<slug>/spec.md`, and `intent/<slug>/plan.md`.
- Keep `intent/README.md`, `intent/TEMPLATE.md`, and `intent/SPEC_TEMPLATE.md` at the `intent/` root.
- Add `intent/SPEC_TEMPLATE.md` for the spec sections: intent, requirements, design, flagged concerns, answered open questions, and carried-forward questions.
- Add `agents/skills/write-spec.md`. The skill reads the accepted intent, the baselines, and the rules, writes `intent/<slug>/spec.md` with `Status: draft`, and stops for human acceptance.
- An agent may write spec `Status: accepted` only after a human explicitly accepts the spec.
- Require a spec for both product and process changes.
- This slice writes `intent/spec-home/spec.md` for itself. After the spec is accepted, write `intent/spec-home/plan.md`.
- Update `intent/README.md`, `AGENTS.md`, `README.md`, `docs/development-guide.md`, `REVIEW.md`, `agents/rules/review.md`, the reviewer agents, `agents/skills/capture-intent.md`, `agents/skills/create-pr.md`, `agents/skills/eng-practices.md`, `agents/skills/tdd.md`, and `agents/skills/sentry-debug-issue.md` so capture, planning, implementation, and review use `intent/<slug>/`.
- New plans live in `intent/<slug>/plan.md` and name that folder's `intent.md` and `spec.md`.
- Leave existing `intent/intent-home.md` and `agents/plans/` files in place. Do not retrofit those historical artifacts in this slice.
- Do not overwrite an accepted spec and leave it accepted. To change an accepted spec, set `Status: draft` first and wait for a new human acceptance.
- Do not record tokens, passwords, API keys, or other secrets in a spec file.
- The slug must match `^[a-z0-9-]+$`. Refuse reserved slugs `readme`, `template`, and `spec-template`.

## Flagged concerns

- Review currently stops unless intent `Status` is `accepted`. A spec-only or shipped-status follow-up is out of scope for this slice.
- `intent/SPEC_TEMPLATE.md` must not be treated as an accepted spec. Review must require the plan-named `intent/<slug>/spec.md`.
- Existing plans on `main` do not name a spec. This slice does not retrofit those historical plans.
- `intent/intent-home.md` stays at the old path so this slice does not rewrite a landed intent.

## Answered open questions

- Spec files live in `intent/<slug>/spec.md`, next to `intent.md` and `plan.md`.
- Process-only changes also require a spec.
- This slice writes a spec for itself.
- Automatic jobs that fire when an intent is accepted stay out of scope.

## Carried-forward questions

None.

Do not record tokens, passwords, API keys, or other secrets in this file.
