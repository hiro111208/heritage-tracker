# Heritage Tracker --- Product Requirements Document

**Version:** 0.6\
**Status:** Draft for review\
**Last updated:** 2026-12-20

## 1. Product overview

Heritage Tracker is a web application for searching and browsing UNESCO World Heritage properties and managing a personal visited history.

Users can search the catalogue and mark properties as visited in order to track their own visits.

The initial release is English only. Catalogue text, country names, and the UI are displayed in English. The API does not accept a locale parameter.

## 2. Functional requirements

| ID | Feature | Priority |
| -- | ------- | -------- |
| FR-001 | Google sign-in and sign-out | Must |
| FR-002 | World Heritage list display | Must |
| FR-003 | Search by World Heritage name | Must |
| FR-004 | Filter by country | Must |
| FR-005 | World Heritage detail display | Must |
| FR-006 | Mark a property as visited | Must |
| FR-007 | Remove visited status | Must |
| FR-008 | Visited list display | Must |
| FR-009 | Visited count display | Should |

## 3. World Heritage list

### FR-002: List display

Display World Heritage properties as cards.

Each card shows:

- World Heritage name
- Country / countries
- Category
- Visited status, when the user is authenticated

Specifications:

- 20 items per page
- Pagination is supported
- Images are not used
- Display language is English

## 4. Search

### FR-003: Keyword search

Provide partial-match search by World Heritage name.

- Case-insensitive
- An empty keyword searches the full catalogue
- Use PostgreSQL `ILIKE`
- Use SQL parameter binding

### FR-004: Country filter

Filter by selecting a country from a dropdown.

- Country options come from the countries present in the World Heritage data
- Country names are displayed in English
- A property associated with multiple countries is included when any of those countries is selected
- No selected country means no country filter

### Search combination

Keyword search and country filter can be used together.

Example:

``` http
GET /api/v1/sites?keyword=fuji&country=JP&page=1&limit=20
```

## 5. World Heritage details

### FR-005: Detail display

Display one property's details in a modal overlay. Authentication is not required.

The modal opens from:

- A catalogue card
- A visited-list item, when the user is signed in

Opening the modal does not change the current path or query string. The catalogue or visited list remains visible behind the modal, including the current filters and page.

The modal can be closed with a close control, the Escape key, or a click on the backdrop. Browser Back does not close the modal, because the URL did not change. Refreshing the page closes the modal.

A request to `/sites/:siteID` redirects to the catalogue and opens that property's modal. The site id is not kept in the address bar after the redirect.

Display:

- Name
- Country / countries
- Category
- Inscription year, when available
- Short description, when available
- Description, when available
- Justification for inscription, when available

The modal also shows loading, not-found, and retryable error states. Signed-in users can mark or unmark the property as visited from the modal.

## 6. Visited sites management

- Authenticated users can mark a property as visited and remove that status
- Store only the visited state
- Do not store a visit date or memo
- Prevent duplicate registration with the `(user_id, site_id)` pair
- Users cannot access another user's visited history

## 7. Non-functional requirements

| ID | Requirement |
| -- | ----------- |
| NFR-001 | Verify JWT signature and claims |
| NFR-002 | Protect against SQL injection |
| NFR-003 | Isolate data between users |
| NFR-004 | Return appropriate HTTP status codes |
| NFR-005 | Use context for database access |
| NFR-006 | Support pagination |
| NFR-007 | Provide unit, integration, and E2E tests |
| NFR-008 | Support local Supabase Auth/Postgres and Docker Compose for the API and frontend |
| NFR-009 | Run GitHub Actions CI/CD |
| NFR-010 | Deploy using free-tier services |

## 8. Out of scope

- SNS and following
- Comments and reviews
- Photo uploads
- Visit dates and memos
- Admin CMS
- Map display
- Editing World Heritage records
- UI localization and multilingual catalogue data
- Locale query parameters, language selection, and translation fallback
- Full-text search
- Password authentication

## 9. Acceptance criteria

| ID | Acceptance criterion |
| -- | -------------------- |
| AC-001 | A user can sign in with Google and sign out |
| AC-002 | Unauthenticated users can browse World Heritage properties |
| AC-003 | Properties can be displayed as cards, 20 per page |
| AC-004 | Properties can be searched by partial name match |
| AC-005 | A country can be selected from a dropdown |
| AC-006 | Keyword search and country filter can be combined |
| AC-007 | Property details can be viewed in a modal from the catalogue and visited list, without leaving the current page |
| AC-008 | Visited status can be added and removed |
| AC-009 | A user cannot operate on another user's visited records |
| AC-010 | Unit, integration, and E2E tests succeed |
| AC-011 | The application can be started with local Supabase and Docker Compose |
| AC-012 | GitHub Actions CI succeeds |
| AC-013 | The application is usable in a public environment |

## 10. Confirmed design decisions

| Item | Decision |
| ---- | -------- |
| List | Cards and pagination |
| Page size | 20 items |
| Search | Partial match on name |
| Country search | Dropdown |
| Search method | PostgreSQL `ILIKE` |
| Language | English only |
| Visited records | Boolean-equivalent state |
| Images | None |
| Detail display | Modal overlay on the catalogue or visited list |
| Detail URL | Opening a modal does not change the URL |
| Legacy detail links | `/sites/:siteID` redirects to the catalogue and opens that property's modal |
