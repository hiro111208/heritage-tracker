DROP INDEX IF EXISTS public.idx_visited_sites_site_id;
DROP INDEX IF EXISTS public.idx_site_countries_country_site;
DROP INDEX IF EXISTS public.idx_world_heritage_sites_name_trgm;

DROP TABLE IF EXISTS public.visited_sites;
DROP TABLE IF EXISTS public.site_countries;
DROP TABLE IF EXISTS public.countries;
DROP TABLE IF EXISTS public.world_heritage_sites;

DROP EXTENSION IF EXISTS pg_trgm;
