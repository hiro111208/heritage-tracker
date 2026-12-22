---
name: capture-intent
description: Capture a change as intent/<slug>/intent.md from intent/TEMPLATE.md. Use when starting a new feature, bug fix, process change, or when the user describes a problem, idea, or requested outcome.
---

# capture-intent

Use this skill when a change is starting and this change has no accepted intent file yet. An accepted intent for a different change does not cover the new request.

## 1. Read the home and baselines

Read `intent/README.md` and `intent/TEMPLATE.md`. Also read:

- `docs/product-requirements.md`
- `docs/architecture.md`
- `docs/database.md`
- `docs/openapi.yaml`
- `docs/testing-strategy.md`

## 2. Interview

Ask only what is still unknown:

- What cannot be done today?
- Who is affected?
- What does better look like?
- What constraints must hold?
- What is out of scope?
- What is still an open question?

Keep the originator's wording. Do not invent requirements.

## 3. Write the file

Choose a short lowercase slug that matches `^[a-z0-9-]+$`. Refuse any other character, including path separators. Refuse the reserved slugs `readme`, `template`, and `spec-template`. Write `intent/<slug>/intent.md` from the template. Do not record tokens, passwords, API keys, or other secrets.

- Set `Status: draft`
- Set `Author` to the originator if known; otherwise use a neutral description
- Set `Date` to today
- If `intent/<slug>/intent.md` already exists with `Status: rejected` or `Status: shipped`, do not overwrite it; choose a new slug
- If `intent/<slug>/intent.md` already exists with `Status: accepted`, do not overwrite it and leave it accepted. To change that intent, set `Status: draft` first, rewrite the file, and wait for a new human acceptance. When the intent `Status` is set to `draft`, also set that folder's spec to `Status: draft` only if the spec is `draft` or `accepted`. Do not overwrite a `rejected` or `shipped` spec; start a new slug
- Do not reuse a leftover `accepted` folder for a new change. Start a new slug
- If the intent conflicts with a `docs/` baseline, stop and report the conflict. The baselines win

## 4. Stop for acceptance

Show the draft to the human. Leave `Status: draft` until the human explicitly accepts the intent. If the human rejects the intent, set `Status: rejected`. Do not start design, planning, or implementation unless the intent `Status` is `accepted`. After the intent is accepted, follow `agents/skills/write-spec.md`. Do not plan or implement unless the spec `Status` is also `accepted`.

## 5. After acceptance

Only after the human explicitly accepts the intent, set `Status: accepted`. Follow `agents/skills/write-spec.md`. Do not plan or implement until the spec `Status` is `accepted`.
