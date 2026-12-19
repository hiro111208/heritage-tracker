---
paths:
  - .
---

# Docker

## Rules

- Always include a `.dockerignore` file and exclude `.git`, logs, and `.env` files to avoid unnecessary context transfer, prevent cache invalidation caused by irrelevant files, and ensure sensitive information is not inadvertently baked into the image.

- Write `CMD` using the `exec` form.