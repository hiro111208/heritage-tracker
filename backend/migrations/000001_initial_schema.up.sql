-- Enable trigram indexes for partial, case-insensitive name search.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 1. World Heritage Sites
CREATE TABLE public.world_heritage_sites (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    unesco_id INTEGER NOT NULL UNIQUE,
    source_uuid UUID UNIQUE,
    name TEXT NOT NULL,
    short_description TEXT,
    description TEXT,
    justification TEXT,
    category TEXT NOT NULL
        CHECK (category IN ('Cultural', 'Natural', 'Mixed')),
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

CREATE INDEX idx_world_heritage_sites_name_trgm
    ON public.world_heritage_sites
    USING GIN (name gin_trgm_ops);

CREATE INDEX idx_site_countries_country_site
    ON public.site_countries (country_code, site_id);

CREATE INDEX idx_visited_sites_site_id
    ON public.visited_sites (site_id);
