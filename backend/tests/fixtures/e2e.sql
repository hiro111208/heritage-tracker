INSERT INTO auth.users (id) VALUES
    ('11111111-1111-1111-1111-111111111111'),
    ('22222222-2222-2222-2222-222222222222');

INSERT INTO countries (iso_code, name) VALUES
    ('FR', 'France'),
    ('IT', 'Italy'),
    ('JP', 'Japan'),
    ('VA', 'Holy See');

INSERT INTO world_heritage_sites (
    unesco_id, name, short_description, description, justification, category, inscription_year, transboundary
)
SELECT
    1000 + g,
    CASE
        WHEN g = 1 THEN 'Fujisan, sacred place and source of artistic inspiration'
        WHEN g = 2 THEN 'Historic Centre of Rome'
        WHEN g = 3 THEN 'Script <b>Site</b>'
        ELSE 'Fixture Site ' || LPAD(g::text, 2, '0')
    END,
    CASE WHEN g = 2 THEN NULL ELSE 'Short description ' || g END,
    CASE WHEN g = 2 THEN NULL ELSE 'Description ' || g END,
    CASE WHEN g = 2 THEN NULL ELSE 'Justification ' || g END,
    CASE WHEN g % 3 = 0 THEN 'Natural' WHEN g % 3 = 1 THEN 'Cultural' ELSE 'Mixed' END,
    CASE WHEN g = 2 THEN NULL ELSE 2000 + g END,
    g = 2
FROM generate_series(1, 24) AS g;

INSERT INTO site_countries (site_id, country_code)
SELECT s.id, 'JP' FROM world_heritage_sites s WHERE s.unesco_id = 1001;

INSERT INTO site_countries (site_id, country_code)
SELECT s.id, c.iso_code
FROM world_heritage_sites s
JOIN countries c ON c.iso_code IN ('IT', 'VA')
WHERE s.unesco_id = 1002;

INSERT INTO site_countries (site_id, country_code)
SELECT s.id, 'FR'
FROM world_heritage_sites s
WHERE s.unesco_id NOT IN (1001, 1002);
