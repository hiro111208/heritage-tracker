INSERT INTO auth.users (id) VALUES
    ('11111111-1111-1111-1111-111111111111'),
    ('22222222-2222-2222-2222-222222222222');

INSERT INTO countries (iso_code, name) VALUES
    ('FR', 'France'),
    ('JP', 'Japan'),
    ('IT', 'Italy'),
    ('VA', 'Holy See');

INSERT INTO world_heritage_sites (
    unesco_id, source_uuid, name, short_description, description, justification,
    category, inscription_year, transboundary
) VALUES
    (660, 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Fujisan, sacred place and source of artistic inspiration', 'A sacred mountain.', 'Located on Honshu Island.', 'Criterion (iii).', 'Cultural', 2013, FALSE),
    (775, 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'Historic Centre of Rome', NULL, NULL, NULL, 'Cultural', 1980, TRUE),
    (900, NULL, 'Percent_Site\Name', 'Literal wildcard site.', NULL, NULL, 'Natural', NULL, FALSE),
    (901, NULL, 'Alpha Site 01', 'Fixture', 'Fixture', 'Fixture', 'Mixed', 2001, FALSE);

INSERT INTO site_countries (site_id, country_code)
SELECT s.id, c.iso_code
FROM world_heritage_sites s
JOIN countries c ON (
    (s.unesco_id = 660 AND c.iso_code = 'JP')
    OR (s.unesco_id = 775 AND c.iso_code IN ('IT', 'VA'))
    OR (s.unesco_id = 900 AND c.iso_code = 'FR')
    OR (s.unesco_id = 901 AND c.iso_code = 'FR')
);
