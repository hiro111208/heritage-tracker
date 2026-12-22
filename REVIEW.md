# Review instructions

Use this file for every change that will land on `main`, including the local review before a pull request exists and the review of the opened pull request. Pass the review set, the plan at `intent/<slug>/plan.md`, and the intent and spec files named by that plan. Do not rely on the implementation conversation. If the plan is not `intent/<slug>/plan.md`, stop.

## Review set

Work on a branch. If the current branch is `main`, stop. Do not review a dirty `main` as if it were a pull request.

Collect all of the following. A plain `git diff` is not enough. Refresh the base first with `git fetch origin main`. If that fetch fails, stop the review. Use a current `origin/main` when it exists. If `origin/main` is missing, update local `main` to match the intended merge base before using it. If that update cannot be done, stop the review.

1. `git diff origin/main...HEAD` when `origin/main` exists; otherwise `git diff main...HEAD`
2. `git diff HEAD` for unstaged and staged tracked changes
3. Every untracked file from `git ls-files --others --exclude-standard`, excluding ignored paths. Read each of those files in full. Untracked files do not appear in `git diff`.
4. The `intent/<slug>/intent.md` and `intent/<slug>/spec.md` files named by the plan. Read both files in full even if they are already on `main` and do not appear in the diff. Stop if the plan names no intent or spec, a named file is missing, either `Status` is not `accepted`, the named files are not in the same `intent/<slug>/` folder, the spec does not name that folder's `intent.md`, the spec `Date` is earlier than the intent `Date`, or a named file is `intent/SPEC_TEMPLATE.md` or another root template. If the intent or spec conflicts with `docs/` baselines, stop. The baselines win.

If any file in the review set changes after a passing review, review again before opening or updating the pull request.

Before choosing the pre-PR or post-PR path, run `gh pr view --json state,headRefOid` when `gh` is available. If that command reports that no pull request exists, review the review set. If `gh` is unavailable during a local review and no pull request is known to exist, review the review set.

If a pull request is known to exist, or if `gh pr view` succeeds, confirm that `state` is `OPEN` and that local `HEAD` matches `headRefOid`. If `gh pr view` fails after a pull request is known to exist, `state` is not `OPEN`, or the SHAs differ, stop. Confirm the working tree is clean. If the working tree is dirty, stop. Then review the same review set again, and also review the pull request diff from `gh pr diff`. If `gh pr diff` fails, stop. Do not replace the review set with the pull request diff alone. Write unresolved P0 and P1 findings on the pull request.

## Passes

Run these passes and tag each finding with its pass:

- Bugs: logic errors, broken edge cases, regressions, missing failure paths
- Security: authorization gaps, injection, secret or token exposure
- Testing: missing coverage for the change, hollow tests, weakened assertions
- Compliance: the change matches the accepted intent and spec named by the plan, the accepted plan, `docs/` baselines, and `agents/rules/`

Launch the existing reviewers in parallel:

- `design-reviewer`: plan and design alignment
- `edge-case-reviewer`: boundary values and failure paths
- `security-reviewer`: auth, injection, and secret handling

## Severity

- **P0**: security issue, data corruption, or functional error. Blocks merge.
- **P1**: serious bug risk or missing tests. Blocks merge unless a human records a skip reason.
- **P2**: style or naming. Fix if cheap; otherwise leave as a nit.

Reserve P0 and P1 for findings that would break behaviour, leak data, or breach a rule. Style is P2.

## Cap the nits

Report at most five P2 findings. Summarize the rest as a count.

## Do not report

- Generated files, lockfiles, and `frontend/dist/`
- Anything CI already enforces, unless the change weakens that check
- Product scope that the plan marked out of scope

## Merge gate

- Do not push or merge to `main` except through a human-approved pull request.
- Open the pull request only from a branch, and only after every reviewed file is committed and pushed.
- A human approves every merge to `main`.
- AI findings do not approve or merge a pull request.
- Refresh `origin/main` with `git fetch origin main` at merge time. If that fetch fails, stop. The pull request branch must be up to date with that current `main`.
- CI on the latest pull request commit must be green before a human merge. A skipped, missing, cancelled, timed-out, or failed CI run is not green.
- The post-pull-request review of the review set and the pull request diff must pass on the latest pull request head before a human merge.
- An AI review pass requires that the three reviewers ran and that unresolved P0 and P1 findings are zero. An empty finding list with no reviewer output is not a pass.
- A human may skip a P1 only with a reason recorded in the pull request description or a pull request comment. That skip is a human decision, not an AI pass.
- Unresolved P0 findings still block merge after repeated review cycles.
- If review cycles repeat more than three times, a human decides remaining P1 and P2 findings. A remaining P1 still needs a recorded skip reason.
- After UI or runtime changes, verify the running app. Diff review cannot catch layout, loading, or state bugs.
