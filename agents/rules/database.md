---
paths:
  - .
---

# Migration Discipline and Scope of Responsibility

## Migration Discipline

- Do not edit migration files that have already been applied. Make corrections via a new, proper migration.

- For production and staging environments, do not roll back; apply fixes using a forward-only approach. Only the development database may be reset.

- Before adding constraints (such as UNIQUE or NOT NULL) to existing tables, use a read-only check query to verify there are no rows that violate the constraint.

- Do not hardcode business configuration values ​​that change over time into functions; instead, reference a configuration table (to avoid requiring a deployment for every change).

## Responsibilities: Database vs. Application

| Database (Enforced by constraints)               | Application (Enforced by code)                   |
| ------------------------------------------------ | ------------------------------------------------ |
| Uniqueness (UNIQUE)                              | Authorization (who can view which rows)          |
| Referential integrity (FK), value ranges (CHECK) | Business workflows (status transition sequences) |
| Invariants that would be broken by concurrency   | Consistency with external services               |

Decision criterion: "Must data integrity remain intact even for writes that bypass the UI (e.g., batch jobs, manual SQL, bugs)?" -> If Yes, use a database constraint; if No, handle it in the application.
