---
paths:
  - .
---

# Architecture

## Structure (Where to place what)

```
src/
|-- features/<feature-name>/ # Core logic; organized by feature
|   |-- <feature-name>.controller.<file-extension> # Request entry point; contains no business logic
|   |-- <feature-name>.service.<file-extension> # Business logic
|   |-- <feature-name>.repository.<file-extension> # Database read/write operations
|   |-- <feature-name>.types.<file-extension> # Type definitions
|-- lib/ # Shared logic used across features only
```

If unsure, ask yourself these questions in this order:

1. Business logic for a specific feature -> `features/<feature-name>/`

2. Infrastructure not belonging to any specific feature -> `lib/`

3. Logic shared across multiple features -> Do not rush to centralize it; place it within each feature first.

## Single Responsibility per File

- You should be able to describe the file's role in a single sentence.

- If a file becomes bloated, split it along the boundaries of responsibilities.

## Feature Boundaries

- Do not query tables belonging to other features directly; go through the service functions of the owning feature.

- Do not write business logic or queries directly in controllers; simply call service functions.

## Separation of Side Effects (Functional Core / Imperative Shell)

- Consolidate business decisions, calculations, and data transformations into pure functions (Functional Core).

- Push DB I/O, external API calls, time/random number generation, and environment variable access to a thin outer layer, keeping it focused on executing the results returned by the Core (Imperative Shell).

- The goal is to maintain complex logic in a form that can be tested without external dependencies.
