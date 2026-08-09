-- +goose Up
INSERT INTO content.poi_types (id, poi_category, code, status, sort_order)
SELECT id::uuid, poi_category, code, 'inactive', sort_order
FROM (VALUES
    ('10000000-0000-5000-8000-000000000001', 'attraction', 'historical', 10),
    ('10000000-0000-5000-8000-000000000002', 'attraction', 'garden', 20),
    ('10000000-0000-5000-8000-000000000003', 'attraction', 'park', 30),
    ('10000000-0000-5000-8000-000000000004', 'attraction', 'temple', 40),
    ('10000000-0000-5000-8000-000000000005', 'attraction', 'natural', 50),
    ('10000000-0000-5000-8000-000000000006', 'attraction', 'landmark', 60),
    ('10000000-0000-5000-8000-000000000007', 'restaurant', 'fine_dining', 10),
    ('10000000-0000-5000-8000-000000000008', 'restaurant', 'casual', 20),
    ('10000000-0000-5000-8000-000000000009', 'restaurant', 'street_food', 30),
    ('10000000-0000-5000-8000-000000000010', 'museum', 'history', 10),
    ('10000000-0000-5000-8000-000000000011', 'museum', 'art', 20),
    ('10000000-0000-5000-8000-000000000012', 'museum', 'science', 30),
    ('10000000-0000-5000-8000-000000000013', 'museum', 'specialty', 40),
    ('10000000-0000-5000-8000-000000000014', 'shopping', 'street', 10),
    ('10000000-0000-5000-8000-000000000015', 'shopping', 'market', 20),
    ('10000000-0000-5000-8000-000000000016', 'shopping', 'mall', 30),
    ('10000000-0000-5000-8000-000000000017', 'shopping', 'outlet', 40),
    ('10000000-0000-5000-8000-000000000018', 'shopping', 'duty_free', 50),
    ('10000000-0000-5000-8000-000000000019', 'experience', 'cultural', 10),
    ('10000000-0000-5000-8000-000000000020', 'experience', 'food', 20),
    ('10000000-0000-5000-8000-000000000021', 'experience', 'sightseeing', 30),
    ('10000000-0000-5000-8000-000000000022', 'experience', 'adventure', 40),
    ('10000000-0000-5000-8000-000000000023', 'experience', 'workshop', 50),
    ('10000000-0000-5000-8000-000000000024', 'experience', 'nature', 60),
    ('10000000-0000-5000-8000-000000000025', 'embassy', 'embassy', 10),
    ('10000000-0000-5000-8000-000000000026', 'embassy', 'consulate', 20),
    ('10000000-0000-5000-8000-000000000027', 'embassy', 'consulate_general', 30)
) AS baseline(id, poi_category, code, sort_order)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_cuisines (id, code, status, sort_order)
SELECT id::uuid, code, 'inactive', sort_order
FROM (VALUES
    ('20000000-0000-5000-8000-000000000001', 'sichuan', 10),
    ('20000000-0000-5000-8000-000000000002', 'cantonese', 20),
    ('20000000-0000-5000-8000-000000000003', 'japanese', 30),
    ('20000000-0000-5000-8000-000000000004', 'korean', 40),
    ('20000000-0000-5000-8000-000000000005', 'french', 50),
    ('20000000-0000-5000-8000-000000000006', 'italian', 60),
    ('20000000-0000-5000-8000-000000000007', 'southeast_asian', 70),
    ('20000000-0000-5000-8000-000000000008', 'halal', 80),
    ('20000000-0000-5000-8000-000000000009', 'vegetarian', 90),
    ('20000000-0000-5000-8000-000000000010', 'other', 100)
) AS baseline(id, code, sort_order)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_shopping_types (id, code, status, sort_order)
SELECT id::uuid, code, 'inactive', sort_order
FROM (VALUES
    ('30000000-0000-5000-8000-000000000001', 'street', 10),
    ('30000000-0000-5000-8000-000000000002', 'market', 20),
    ('30000000-0000-5000-8000-000000000003', 'mall', 30),
    ('30000000-0000-5000-8000-000000000004', 'outlet', 40),
    ('30000000-0000-5000-8000-000000000005', 'duty_free', 50)
) AS baseline(id, code, sort_order)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_experience_categories (id, code, status, sort_order)
SELECT id::uuid, code, 'inactive', sort_order
FROM (VALUES
    ('40000000-0000-5000-8000-000000000001', 'cultural', 10),
    ('40000000-0000-5000-8000-000000000002', 'food', 20),
    ('40000000-0000-5000-8000-000000000003', 'sightseeing', 30),
    ('40000000-0000-5000-8000-000000000004', 'adventure', 40),
    ('40000000-0000-5000-8000-000000000005', 'workshop', 50),
    ('40000000-0000-5000-8000-000000000006', 'nature', 60)
) AS baseline(id, code, sort_order)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_facilities (id, code, icon, status, sort_order)
SELECT id::uuid, code, icon, 'inactive', sort_order
FROM (VALUES
    ('50000000-0000-5000-8000-000000000001', 'wifi', 'wifi', 10),
    ('50000000-0000-5000-8000-000000000002', 'parking', 'parking', 20),
    ('50000000-0000-5000-8000-000000000003', 'restroom', 'restroom', 30),
    ('50000000-0000-5000-8000-000000000004', 'wheelchair', 'accessibility', 40),
    ('50000000-0000-5000-8000-000000000005', 'elevator', 'elevator', 50),
    ('50000000-0000-5000-8000-000000000006', 'guide', 'guide', 60),
    ('50000000-0000-5000-8000-000000000007', 'audioguide', 'audio', 70),
    ('50000000-0000-5000-8000-000000000008', 'shop', 'shop', 80),
    ('50000000-0000-5000-8000-000000000009', 'cafe', 'cafe', 90),
    ('50000000-0000-5000-8000-000000000010', 'restaurant', 'restaurant', 100)
) AS baseline(id, code, icon, sort_order)
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM content.poi_facilities WHERE id IN (
    '50000000-0000-5000-8000-000000000001', '50000000-0000-5000-8000-000000000002',
    '50000000-0000-5000-8000-000000000003', '50000000-0000-5000-8000-000000000004',
    '50000000-0000-5000-8000-000000000005', '50000000-0000-5000-8000-000000000006',
    '50000000-0000-5000-8000-000000000007', '50000000-0000-5000-8000-000000000008',
    '50000000-0000-5000-8000-000000000009', '50000000-0000-5000-8000-000000000010'
);
DELETE FROM content.poi_experience_categories WHERE id BETWEEN '40000000-0000-5000-8000-000000000001' AND '40000000-0000-5000-8000-000000000006';
DELETE FROM content.poi_shopping_types WHERE id BETWEEN '30000000-0000-5000-8000-000000000001' AND '30000000-0000-5000-8000-000000000005';
DELETE FROM content.poi_cuisines WHERE id BETWEEN '20000000-0000-5000-8000-000000000001' AND '20000000-0000-5000-8000-000000000010';
DELETE FROM content.poi_types WHERE id BETWEEN '10000000-0000-5000-8000-000000000001' AND '10000000-0000-5000-8000-000000000027';
