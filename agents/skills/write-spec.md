---
name: write-spec
description: Write intent/<slug>/spec.md from an accepted intent. Use after a human accepts an intent and before planning or implementation.
---

# write-spec

Use this skill when an intent is accepted and this change has no accepted spec yet, or when the intent was rewritten and accepted again after a spec already existed.

## 1. Read the intent and baselines

Validate the slug before reading any path. The slug must match `^[a-z0-9-]+$`. Refuse any other character, including path separators. Refuse reserved slugs `readme`, `template`, and `spec-template`. Stop if `intent/SPEC_TEMPLATE.md` is missing.

Read `intent/<slug>/intent.md` in full. Stop if the file is missing or `Status` is not `accepted`. If the intent conflicts with a `docs/` baseline, stop. The baselines win. Also read:

- `intent/README.md`
- `intent/SPEC_TEMPLATE.md`
- `docs/product-requirements.md`
- `docs/architecture.md`
- `docs/database.md`
- `docs/openapi.yaml`
- `docs/testing-strategy.md`
- `agents/rules/` files that match the likely change
- `agents/skills/` files that encode existing process constraints

Apply those baselines, rules, and skills as constraints while writing the spec.

## 2. Write the spec

Write `intent/<slug>/spec.md` from `intent/SPEC_TEMPLATE.md`. Name that folder's `intent.md` in the spec.

- Set `Status: draft`
- Set `Date` to today
- Answer or carry forward every open question from the intent
- Flag concerns where repo rules, skills, baselines, or the intent conflict
- Do not record tokens, passwords, API keys, or other secrets
- If the spec conflicts with a `docs/` baseline, stop and report the conflict. The baselines win
- If `intent/<slug>/spec.md` already exists with `Status: rejected` or `Status: shipped`, do not overwrite it; start a new slug. This rule takes precedence over rewriting a spec after an intent rewrite
- If the intent was rewritten and accepted again, and the existing spec is `draft` or `accepted`, set that spec `Status: draft` and rewrite it from the current intent. Do not plan from a spec written for an earlier intent. This rewrite rule takes precedence over leaving an accepted spec unchanged
- If `intent/<slug>/spec.md` already exists with `Status: accepted` and the intent was not rewritten, do not overwrite it and leave it accepted. To change that spec, set `Status: draft` first, rewrite the file, and wait for a new human acceptance

## 3. Stop for acceptance

Show the draft to the human. Leave `Status: draft` until the human explicitly accepts the spec. If the human rejects the spec, set `Status: rejected`. Do not start planning or implementation unless the intent `Status` and the spec `Status` are both `accepted`.

## 4. After acceptance

Only after the human explicitly accepts the spec, set `Status: accepted`. Stop if the intent `Status` is no longer `accepted`. Stop if the spec `Date` is earlier than the intent `Date`, or if the spec does not name that folder's `intent.md`. Planning may then write `intent/<slug>/plan.md` and name that folder's `intent.md` and `spec.md`.
