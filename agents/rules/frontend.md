---
paths:
  - frontend/**
---

# Frontend Rules

## General Rules

- Use React with TypeScript.
- Use mobile-first layout.
- Use arrow function components.

## Architecture

- Organise by feature under `frontend/src/features/`: `catalogue`, `visited`, `site-detail`, `auth`.
- Keep shared UI in `frontend/src/components/` and HTTP clients in `frontend/src/api/`.
- One file, one responsibility.
- Keep fetch logic in `frontend/src/api/`. Pages and components call those clients.
- Do not put catalogue or visited business rules only in JSX when they can be a named function.

Current layout:

``` text
frontend/src/
|-- api/
|-- app/
|-- components/
|-- features/auth/
|-- features/catalogue/
|-- features/site-detail/
|-- features/visited/
```

## UI behaviour

- Catalogue keyword, country, and page live in the URL query string.
- Search runs on the Search button, not on every keystroke.
- Property details open in a modal. Opening the modal does not change the catalogue URL.
- Render catalogue text as React text. Do not use `dangerouslySetInnerHTML`.
