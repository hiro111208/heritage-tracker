# Intent home

`intent/` is the version-controlled home for change intent. Each product or process change starts as one markdown file here, written from `intent/TEMPLATE.md`.

The file is a proto-spec in the originator's terms: problem, outcome, affected users and systems, constraints, and open questions. It is not the implementation plan.

## Status

- `draft`: captured, not yet accepted
- `accepted`: a human accepted it; design and planning may start
- `rejected`: a human closed it; do not implement it
- `shipped`: the accepted change landed on `main`

A human decides acceptance. An agent may write `Status: accepted` only after that human explicitly accepts the intent. An agent may not accept an intent on its own.

After the change merges to `main`, set `Status: shipped` on a branch and land that status change through the pull request gate. Do not reuse a `shipped` or leftover `accepted` intent for a new change. Start a new slug.

## Naming

Use `intent/<slug>.md`. The slug must match `^[a-z0-9-]+$`, such as `visited-count`. Refuse path separators and any other character. Do not use the reserved slugs `readme` or `template`.

Keep `intent/TEMPLATE.md` and this README unchanged unless the template itself is the change.

Do not record tokens, passwords, API keys, or other secrets in an intent file.

Do not overwrite a `rejected` or `shipped` file. Start a new slug if the idea returns.

Do not overwrite an `accepted` file and leave `Status: accepted`. To change an accepted intent, set `Status: draft` first, rewrite the file, and wait for a new human acceptance.

## Chain

1. Capture or update the intent.
2. A human accepts it, and the file records `Status: accepted`.
3. Write the implementation plan in `agents/plans/` and name the intent file.
4. Implement on a branch, then follow `REVIEW.md`.
5. After merge, set `Status: shipped`.

`docs/product-requirements.md`, `docs/architecture.md`, `docs/database.md`, `docs/openapi.yaml`, and `docs/testing-strategy.md` remain the baselines. An accepted intent may refine a single change. If it conflicts with a baseline, stop and resolve the conflict before planning. The baselines win.
