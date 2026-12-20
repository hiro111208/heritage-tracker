# Heritage Tracker --- Database Design

**Version:** 1.0\
**Status:** Accepted baseline\
**Last updated:** 2026-12-19

## 1. Overview

The initial schema contains four application tables:

1.  `public.world_heritage_sites`
2.  `public.countries`
3.  `public.site_countries`
4.  `public.visited_sites`

Supabase Auth owns user identities in `auth.users`. No separate application `users` table is required for the MVP.

## 2. Relationships

``` text
world_heritage_sites 1 --- N site_countries N --- 1 countries

auth.users           1 --- N visited_sites N --- 1 world_heritage_sites
```

A property can be associated with multiple countries. A user can mark many properties as visited. The composite primary key on `visited_sites` prevents duplicate registrations for the same user/property pair.

## 3. DDL

The following is the agreed baseline DDL. Apply it through a versioned database migration rather than making undocumented manual schema changes.

``` sql

-- Enable trigram indexes for partial, case-insensitive name search.
CREATE EXTENSION IF NOT EXISTS pg_trgm;


-- 1. World Heritage Sites
CREATE TABLE public.world_heritage_sites (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- UNESCO dataset identifier
    unesco_id INTEGER NOT NULL UNIQUE,

    -- Original dataset UUID; nullable to tolerate missing source values
    source_uuid UUID UNIQUE,

    name TEXT NOT NULL,
    short_description TEXT,
    description TEXT,
    justification TEXT,

    category TEXT NOT NULL
        CHECK (category IN ('Cultural', 'Natural', 'Mixed')),

    -- Nullable in case the source dataset has missing values
    inscription_year SMALLINT
        CHECK (
            inscription_year IS NULL
            OR inscription_year BETWEEN 1 AND 9999
        ),

    transboundary BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- 2. Countries
CREATE TABLE public.countries (
    iso_code VARCHAR(2) PRIMARY KEY
        CHECK (char_length(iso_code) = 2),

    name TEXT NOT NULL
);


-- 3. Site-Country relationship
CREATE TABLE public.site_countries (
    site_id BIGINT NOT NULL
        REFERENCES public.world_heritage_sites(id)
        ON DELETE CASCADE,

    country_code VARCHAR(2) NOT NULL
        REFERENCES public.countries(iso_code)
        ON DELETE RESTRICT,

    PRIMARY KEY (site_id, country_code)
);


-- 4. Visited Sites
CREATE TABLE public.visited_sites (
    user_id UUID NOT NULL
        REFERENCES auth.users(id)
        ON DELETE CASCADE,

    site_id BIGINT NOT NULL
        REFERENCES public.world_heritage_sites(id)
        ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (user_id, site_id)
);


-- Indexes
CREATE INDEX idx_world_heritage_sites_name_trgm
    ON public.world_heritage_sites
    USING GIN (name gin_trgm_ops);

CREATE INDEX idx_site_countries_country_site
    ON public.site_countries (country_code, site_id);

CREATE INDEX idx_visited_sites_site_id
    ON public.visited_sites (site_id);

```

## 4. Table notes

### `world_heritage_sites`

-   `id` is the internal application key.
-   `unesco_id` identifies the source catalogue record and is unique.
-   `source_uuid` preserves the source UUID when present; it is nullable to tolerate missing source values.
-   Text content is stored in English only.
-   `category` is constrained to the three supported values.
-   `inscription_year` is nullable because source completeness must not be assumed.
-   `created_at` records when the catalogue row was inserted into this database; it is not the inscription date.

### `countries`

-   `iso_code` is the ISO alpha-2 identifier used by the API filter.
-   `name` stores the English country/States Party label used for display.
-   Do not assume country names are globally unique; the ISO code is the key.

### `site_countries`

-   Models the many-to-many relationship between properties and countries.
-   `(site_id, country_code)` prevents duplicate associations.
-   The reverse index `(country_code, site_id)` supports country filtering.
-   `ON DELETE RESTRICT` prevents deleting a country while associations still exist.

### `visited_sites`

-   References Supabase Auth's `auth.users(id)`.
-   `(user_id, site_id)` is both the primary key and duplicate-registration guard.
-   `created_at` is the time the visited status was added, not a user-entered visit date.
-   The primary key supports lookups by `user_id`; the additional `site_id` index supports reverse foreign-key lookups.

## 5. Query conventions

### Name search

Use parameterized SQL and case-insensitive partial matching. The trigram GIN index supports patterns such as `ILIKE '%fuji%'`.

Keyword search treats `\`, `%`, and `_` as literal user input. Escape those characters before constructing the `ILIKE` pattern and specify `ESCAPE '\'`. Trim the keyword first. An empty value after trim means no name filter. Reject a trimmed keyword longer than 100 characters.

### Country filter

Use `EXISTS` against `site_countries` so a property associated with multiple countries does not appear multiple times in the result. Country codes are case-insensitive at the API boundary and normalized to uppercase before querying. A well-formed unknown code returns no rows.

### Visited state

For an authenticated catalogue or detail request, use an `EXISTS` expression scoped to the verified user ID. For an anonymous request, return `false` for every `visited` field.

Local and test databases also create a minimal `auth.users` stub so `visited_sites.user_id` can reference a UUID primary key. Production uses real Supabase `auth.users` and does not apply the stub.

### Pagination

Use a deterministic order, for example `ORDER BY name, id`, with validated `LIMIT` and `OFFSET`. The API defaults to page 1 and limit 20 and caps limit at 100.

## 6. Source CSV import mapping

Expected source columns include:

  --------------------------------------------------------------------------------------
  CSV column                                  Destination
  ------------------------------------------- ------------------------------------------
  `ID`                                        `world_heritage_sites.unesco_id`

  `UUID`                                      `world_heritage_sites.source_uuid`

  `Name (English)`                            `world_heritage_sites.name`

  `Short description (English)`               `world_heritage_sites.short_description`

  `Description (English)`                     `world_heritage_sites.description`

  `Justification for inscription (English)`   `world_heritage_sites.justification`

  `Category`                                  `world_heritage_sites.category`

  `Year of inscription`                       `world_heritage_sites.inscription_year`

  `Transboundary`                             `world_heritage_sites.transboundary`

  `States Parties`                            `countries.name`

  `States Parties (ISO codes)`                `countries.iso_code`
  --------------------------------------------------------------------------------------

Before writing the importer: - Inspect actual CSV delimiters and quoting with a CSV parser; do not split raw lines on commas.
- Verify how multiple States Parties and ISO codes are represented and ensure the two lists are aligned.
- If a source row has no ISO codes, import the property without `site_countries` rows. The current UNESCO CSV does this for Old City of Jerusalem and its Walls.
- Handle empty values and source category variants explicitly.
- Validate that every referenced country code is loaded into `countries`.
- Make import repeatable using `unesco_id` as the stable unique key.
- Keep the import script separate from request-time application code.

## 7. Security and RLS note

The Go API must always scope visited-record operations by the UUID from a verified JWT. If the API uses a service-role database credential, Supabase RLS is bypassed. RLS must not be treated as the security boundary in that configuration. A later hardening step may introduce a database role and request-scoped identity/policies, but it must be designed and tested explicitly.

## 8. Future schema changes

Any schema change must:
1. Be represented by a new migration.
2. Update this document.
3. Update affected repository queries and API contracts.
4. Include appropriate tests.
5. Be reviewed for backward compatibility.
