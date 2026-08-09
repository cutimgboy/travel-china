INSERT INTO content.cities (
    id, code, country_code, timezone, status, version, location, sort_order
) VALUES (
    '60000000-0000-5000-8000-000000000001',
    'shenzhen',
    'CN',
    'Asia/Shanghai',
    'online',
    1,
    ST_SetSRID(ST_MakePoint(114.0579, 22.5431), 4326)::geography,
    10
)
ON CONFLICT DO NOTHING;

INSERT INTO platform.media_assets (
    id, storage_key, mime_type, byte_size, sha256, width, height,
    rights_status, rights_source, rights_confirmed_at,
    publication_status, processing_status, version
) VALUES (
    '70000000-0000-5000-8000-000000000001',
    'dev/synthetic/shenzhen-placeholder.svg',
    'image/svg+xml',
    256,
    '0000000000000000000000000000000000000000000000000000000000000001',
    1200,
    800,
    'cleared',
    'Travel China synthetic fixture; no third-party content',
    '2026-08-10T00:00:00Z',
    'public',
    'ready',
    1
)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_types (id, poi_category, code, status, sort_order) VALUES
    ('1f000000-0000-5000-8000-000000000001', 'attraction', 'dev_test_type', 'active', 9000)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_cuisines (id, code, status, sort_order) VALUES
    ('2f000000-0000-5000-8000-000000000001', 'dev_test_cuisine', 'active', 9000)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_shopping_types (id, code, status, sort_order) VALUES
    ('3f000000-0000-5000-8000-000000000001', 'dev_test_shopping_type', 'active', 9000)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_experience_categories (id, code, status, sort_order) VALUES
    ('4f000000-0000-5000-8000-000000000001', 'dev_test_experience_category', 'active', 9000)
ON CONFLICT DO NOTHING;

INSERT INTO content.poi_facilities (id, code, icon, status, sort_order) VALUES
    ('5f000000-0000-5000-8000-000000000001', 'dev_test_facility', 'test', 'active', 9000)
ON CONFLICT DO NOTHING;

INSERT INTO content.dictionary_translations (
    id, dictionary_kind, dictionary_item_id, locale, name
) VALUES
    ('81000000-0000-5000-8000-000000000001', 'type', '1f000000-0000-5000-8000-000000000001', 'en', 'Synthetic type fixture [en]'),
    ('81000000-0000-5000-8000-000000000002', 'type', '1f000000-0000-5000-8000-000000000001', 'zh', '合成类型夹具 [zh]'),
    ('81000000-0000-5000-8000-000000000003', 'type', '1f000000-0000-5000-8000-000000000001', 'zh-TW', '合成類型夾具 [zh-TW]'),
    ('81000000-0000-5000-8000-000000000004', 'type', '1f000000-0000-5000-8000-000000000001', 'ja', '合成タイプ fixture [ja]'),
    ('81000000-0000-5000-8000-000000000005', 'type', '1f000000-0000-5000-8000-000000000001', 'ko', '합성 유형 fixture [ko]'),
    ('81000000-0000-5000-8000-000000000006', 'type', '1f000000-0000-5000-8000-000000000001', 'vi', 'Loại tổng hợp fixture [vi]'),
    ('81000000-0000-5000-8000-000000000007', 'type', '1f000000-0000-5000-8000-000000000001', 'th', 'ประเภทสังเคราะห์ fixture [th]'),
    ('81000000-0000-5000-8000-000000000008', 'type', '1f000000-0000-5000-8000-000000000001', 'ms', 'Jenis sintetik fixture [ms]'),
    ('81000000-0000-5000-8000-000000000009', 'type', '1f000000-0000-5000-8000-000000000001', 'fr', 'Type synthétique fixture [fr]'),
    ('81000000-0000-5000-8000-000000000010', 'type', '1f000000-0000-5000-8000-000000000001', 'it', 'Tipo sintetico fixture [it]'),
    ('81000000-0000-5000-8000-000000000011', 'type', '1f000000-0000-5000-8000-000000000001', 'id', 'Jenis sintetis fixture [id]'),
    ('81000000-0000-5000-8000-000000000012', 'type', '1f000000-0000-5000-8000-000000000001', 'ru', 'Синтетический тип fixture [ru]'),
    ('81000000-0000-5000-8000-000000000013', 'type', '1f000000-0000-5000-8000-000000000001', 'pt', 'Tipo sintético fixture [pt]'),
    ('82000000-0000-5000-8000-000000000001', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'en', 'Synthetic cuisine fixture [en]'),
    ('82000000-0000-5000-8000-000000000002', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'zh', '合成菜系夹具 [zh]'),
    ('82000000-0000-5000-8000-000000000003', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'zh-TW', '合成菜系夾具 [zh-TW]'),
    ('82000000-0000-5000-8000-000000000004', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'ja', '合成料理 fixture [ja]'),
    ('82000000-0000-5000-8000-000000000005', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'ko', '합성 요리 fixture [ko]'),
    ('82000000-0000-5000-8000-000000000006', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'vi', 'Ẩm thực tổng hợp fixture [vi]'),
    ('82000000-0000-5000-8000-000000000007', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'th', 'อาหารสังเคราะห์ fixture [th]'),
    ('82000000-0000-5000-8000-000000000008', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'ms', 'Masakan sintetik fixture [ms]'),
    ('82000000-0000-5000-8000-000000000009', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'fr', 'Cuisine synthétique fixture [fr]'),
    ('82000000-0000-5000-8000-000000000010', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'it', 'Cucina sintetica fixture [it]'),
    ('82000000-0000-5000-8000-000000000011', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'id', 'Masakan sintetis fixture [id]'),
    ('82000000-0000-5000-8000-000000000012', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'ru', 'Синтетическая кухня fixture [ru]'),
    ('82000000-0000-5000-8000-000000000013', 'cuisine', '2f000000-0000-5000-8000-000000000001', 'pt', 'Culinária sintética fixture [pt]'),
    ('83000000-0000-5000-8000-000000000001', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'en', 'Synthetic shopping type fixture [en]'),
    ('83000000-0000-5000-8000-000000000002', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'zh', '合成商城类型夹具 [zh]'),
    ('83000000-0000-5000-8000-000000000003', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'zh-TW', '合成商城類型夾具 [zh-TW]'),
    ('83000000-0000-5000-8000-000000000004', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'ja', '合成ショッピング fixture [ja]'),
    ('83000000-0000-5000-8000-000000000005', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'ko', '합성 쇼핑 fixture [ko]'),
    ('83000000-0000-5000-8000-000000000006', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'vi', 'Mua sắm tổng hợp fixture [vi]'),
    ('83000000-0000-5000-8000-000000000007', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'th', 'ช้อปปิ้งสังเคราะห์ fixture [th]'),
    ('83000000-0000-5000-8000-000000000008', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'ms', 'Beli-belah sintetik fixture [ms]'),
    ('83000000-0000-5000-8000-000000000009', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'fr', 'Commerce synthétique fixture [fr]'),
    ('83000000-0000-5000-8000-000000000010', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'it', 'Shopping sintetico fixture [it]'),
    ('83000000-0000-5000-8000-000000000011', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'id', 'Belanja sintetis fixture [id]'),
    ('83000000-0000-5000-8000-000000000012', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'ru', 'Синтетический магазин fixture [ru]'),
    ('83000000-0000-5000-8000-000000000013', 'shopping_type', '3f000000-0000-5000-8000-000000000001', 'pt', 'Compras sintéticas fixture [pt]'),
    ('84000000-0000-5000-8000-000000000001', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'en', 'Synthetic experience fixture [en]'),
    ('84000000-0000-5000-8000-000000000002', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'zh', '合成体验夹具 [zh]'),
    ('84000000-0000-5000-8000-000000000003', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'zh-TW', '合成體驗夾具 [zh-TW]'),
    ('84000000-0000-5000-8000-000000000004', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'ja', '合成体験 fixture [ja]'),
    ('84000000-0000-5000-8000-000000000005', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'ko', '합성 체험 fixture [ko]'),
    ('84000000-0000-5000-8000-000000000006', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'vi', 'Trải nghiệm tổng hợp fixture [vi]'),
    ('84000000-0000-5000-8000-000000000007', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'th', 'ประสบการณ์สังเคราะห์ fixture [th]'),
    ('84000000-0000-5000-8000-000000000008', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'ms', 'Pengalaman sintetik fixture [ms]'),
    ('84000000-0000-5000-8000-000000000009', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'fr', 'Expérience synthétique fixture [fr]'),
    ('84000000-0000-5000-8000-000000000010', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'it', 'Esperienza sintetica fixture [it]'),
    ('84000000-0000-5000-8000-000000000011', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'id', 'Pengalaman sintetis fixture [id]'),
    ('84000000-0000-5000-8000-000000000012', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'ru', 'Синтетический опыт fixture [ru]'),
    ('84000000-0000-5000-8000-000000000013', 'experience_category', '4f000000-0000-5000-8000-000000000001', 'pt', 'Experiência sintética fixture [pt]'),
    ('85000000-0000-5000-8000-000000000001', 'facility', '5f000000-0000-5000-8000-000000000001', 'en', 'Synthetic facility fixture [en]'),
    ('85000000-0000-5000-8000-000000000002', 'facility', '5f000000-0000-5000-8000-000000000001', 'zh', '合成设施夹具 [zh]'),
    ('85000000-0000-5000-8000-000000000003', 'facility', '5f000000-0000-5000-8000-000000000001', 'zh-TW', '合成設施夾具 [zh-TW]'),
    ('85000000-0000-5000-8000-000000000004', 'facility', '5f000000-0000-5000-8000-000000000001', 'ja', '合成施設 fixture [ja]'),
    ('85000000-0000-5000-8000-000000000005', 'facility', '5f000000-0000-5000-8000-000000000001', 'ko', '합성 시설 fixture [ko]'),
    ('85000000-0000-5000-8000-000000000006', 'facility', '5f000000-0000-5000-8000-000000000001', 'vi', 'Tiện ích tổng hợp fixture [vi]'),
    ('85000000-0000-5000-8000-000000000007', 'facility', '5f000000-0000-5000-8000-000000000001', 'th', 'สิ่งอำนวยความสะดวกสังเคราะห์ fixture [th]'),
    ('85000000-0000-5000-8000-000000000008', 'facility', '5f000000-0000-5000-8000-000000000001', 'ms', 'Kemudahan sintetik fixture [ms]'),
    ('85000000-0000-5000-8000-000000000009', 'facility', '5f000000-0000-5000-8000-000000000001', 'fr', 'Équipement synthétique fixture [fr]'),
    ('85000000-0000-5000-8000-000000000010', 'facility', '5f000000-0000-5000-8000-000000000001', 'it', 'Servizio sintetico fixture [it]'),
    ('85000000-0000-5000-8000-000000000011', 'facility', '5f000000-0000-5000-8000-000000000001', 'id', 'Fasilitas sintetis fixture [id]'),
    ('85000000-0000-5000-8000-000000000012', 'facility', '5f000000-0000-5000-8000-000000000001', 'ru', 'Синтетическое удобство fixture [ru]'),
    ('85000000-0000-5000-8000-000000000013', 'facility', '5f000000-0000-5000-8000-000000000001', 'pt', 'Instalação sintética fixture [pt]')
ON CONFLICT DO NOTHING;
