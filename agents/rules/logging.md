---
paths:
  - .
---

# Structuring, Summarization, and Prohibition of Sensitive Values

## Rules

1. Logs must go through the common functions in `src/lib/logging/` (writing directly bypasses `requestId` assignment and masking processes).
2. Wrap only external I/O, side effects, and operations that can fail (e.g., DB access, external API calls, sending notifications). Do not wrap pure functions (doing so only adds noise).
3. Always re-throw errors after logging them; do not swallow errors and return a success response.
4. Log only summaries of arguments (e.g., IDs); do not pass entire objects.
5. Log `info` only for successful external API calls, operations exceeding one second, and critical events. Remain silent on other successes (to avoid increasing log noise).

## Standard Keys

| Key         | Content                               |
| ----------- | ------------------------------------- |
| `name`      | `domain.function` format              |
| `userId`    | ID of the relevant entity             |
| `requestId` | ID per request                        |
| `err`       | Formatted as `{name, message, stack}` |
| `ms`        | Duration                              |

## Do Not Log Sensitive Values

Never write authentication tokens, password reset links, API keys, credit card/bank account details, or raw personal information to any logs.
