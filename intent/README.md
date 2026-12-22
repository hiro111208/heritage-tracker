# Intent home

`intent/` is the version-controlled home for each change. A new product or process change lives in `intent/<slug>/` as `intent.md`, then `spec.md`, then `plan.md`.

`intent.md` is a proto-spec in the originator's terms: problem, outcome, affected users and systems, constraints, and open questions. `spec.md` records the requirements and design decisions. `plan.md` is the implementation plan.

## Status

Intent and spec files use:

- `draft`: captured, not yet accepted
- `accepted`: a human accepted it
- `rejected`: a human closed it; do not implement it
- `shipped`: the accepted change landed on `main`

A human decides acceptance. An agent may write `Status: accepted` only after that human explicitly accepts the file. An agent may not accept an intent or spec on its own.

A human accepts the intent before a spec is written. A human accepts the spec before planning or implementation.

After the change merges to `main`, set the intent and spec `Status: shipped` on a branch and land that status change through the pull request gate. Do not reuse a `shipped` or leftover `accepted` folder for a new change. Start a new slug.

## Naming

Use `intent/<slug>/`, with `intent.md`, `spec.md`, and `plan.md` inside it. The slug must match `^[a-z0-9-]+$`, such as `visited-count`. Refuse path separators and any other character. Do not use the reserved slugs `readme`, `template`, or `spec-template`.

Keep `intent/TEMPLATE.md`, `intent/SPEC_TEMPLATE.md`, and this README unchanged unless the template itself is the change.

Do not record tokens, passwords, API keys, or other secrets in an intent, spec, or plan file.

Do not overwrite a `rejected` or `shipped` intent or spec. Start a new slug if the idea returns.

Do not overwrite an `accepted` intent or spec and leave `Status: accepted`. To change an accepted file, set `Status: draft` first, rewrite it, and wait for a new human acceptance. When an accepted intent is set back to `draft`, also set that folder's spec `Status: draft` only if the spec is `draft` or `accepted`. Do not overwrite a `rejected` or `shipped` spec.

Existing `intent/intent-home.md` and `agents/plans/` files stay in place as historical artifacts.

## Chain

1. Capture or update `intent/<slug>/intent.md` from `intent/TEMPLATE.md`.
2. A human accepts it, and the file records `Status: accepted`.
3. Write `intent/<slug>/spec.md` from `intent/SPEC_TEMPLATE.md`. Follow `agents/skills/write-spec.md`.
4. A human accepts the spec, and the file records `Status: accepted`.
5. Write `intent/<slug>/plan.md`. The plan names that folder's `intent.md` and `spec.md`.
6. Implement on a branch, then follow `REVIEW.md`.
7. After merge, set the intent and spec `Status: shipped`.

`docs/product-requirements.md`, `docs/architecture.md`, `docs/database.md`, `docs/openapi.yaml`, and `docs/testing-strategy.md` remain the baselines. An accepted intent or spec may refine a single change. If either conflicts with a baseline, stop and resolve the conflict before planning. The baselines win.
