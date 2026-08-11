-- name: FindReferenceOrphans :many
WITH orphan_refs(family, source_id) AS (
    SELECT 'city'::text, p.id FROM content.pois p LEFT JOIN content.cities c ON c.id=p.city_id AND c.deleted_at IS NULL WHERE c.id IS NULL
    UNION ALL
    SELECT 'dictionary_type', p.id FROM content.pois p LEFT JOIN content.poi_types d ON d.id=p.sub_type_id AND d.poi_category=p.poi_category AND d.status='active' WHERE p.sub_type_id IS NOT NULL AND d.id IS NULL
    UNION ALL
    SELECT 'dictionary_cuisine', p.id FROM content.pois p LEFT JOIN content.poi_cuisines d ON d.id=p.cuisine_id AND d.status='active' WHERE p.cuisine_id IS NOT NULL AND d.id IS NULL
    UNION ALL
    SELECT 'dictionary_shopping_type', p.id FROM content.pois p LEFT JOIN content.poi_shopping_types d ON d.id=p.shopping_type_id AND d.status='active' WHERE p.shopping_type_id IS NOT NULL AND d.id IS NULL
    UNION ALL
    SELECT 'dictionary_experience_category', p.id FROM content.pois p LEFT JOIN content.poi_experience_categories d ON d.id=p.experience_category_id AND d.status='active' WHERE p.experience_category_id IS NOT NULL AND d.id IS NULL
    UNION ALL
    SELECT 'dictionary_facility', l.id FROM content.poi_facility_links l LEFT JOIN content.poi_facilities d ON d.id=l.facility_id AND d.status='active' WHERE d.id IS NULL
    UNION ALL
    SELECT 'dictionary_translation', t.id
    FROM content.dictionary_translations t
    WHERE (t.dictionary_kind='type' AND NOT EXISTS (SELECT 1 FROM content.poi_types d WHERE d.id=t.dictionary_item_id AND d.status='active'))
       OR (t.dictionary_kind='cuisine' AND NOT EXISTS (SELECT 1 FROM content.poi_cuisines d WHERE d.id=t.dictionary_item_id AND d.status='active'))
       OR (t.dictionary_kind='shopping_type' AND NOT EXISTS (SELECT 1 FROM content.poi_shopping_types d WHERE d.id=t.dictionary_item_id AND d.status='active'))
       OR (t.dictionary_kind='experience_category' AND NOT EXISTS (SELECT 1 FROM content.poi_experience_categories d WHERE d.id=t.dictionary_item_id AND d.status='active'))
       OR (t.dictionary_kind='facility' AND NOT EXISTS (SELECT 1 FROM content.poi_facilities d WHERE d.id=t.dictionary_item_id AND d.status='active'))
    UNION ALL
    SELECT 'media', m.id FROM content.poi_media m LEFT JOIN platform.media_assets a ON a.id=m.media_asset_id AND a.deleted_at IS NULL WHERE a.id IS NULL
    UNION ALL
    SELECT 'poi_translation', child.id FROM content.poi_translations child LEFT JOIN content.pois p ON p.id=child.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'poi_opening_period', child.id FROM content.poi_opening_periods child LEFT JOIN content.pois p ON p.id=child.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'poi_media', child.id FROM content.poi_media child LEFT JOIN content.pois p ON p.id=child.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'poi_media_translation', child.id FROM content.poi_media_translations child LEFT JOIN content.poi_media parent ON parent.id=child.poi_media_id WHERE parent.id IS NULL
    UNION ALL
    SELECT 'poi_facility_link', child.id FROM content.poi_facility_links child LEFT JOIN content.pois p ON p.id=child.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'poi_embassy', child.id FROM content.poi_embassies child LEFT JOIN content.pois p ON p.id=child.poi_id AND p.poi_category='embassy' AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'poi_status_log', child.id FROM content.poi_status_log child LEFT JOIN content.pois p ON p.id=child.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'current_publication', p.id FROM content.pois p LEFT JOIN content.poi_publication_versions v ON v.id=p.current_publication_id AND v.poi_id=p.id WHERE p.current_publication_id IS NOT NULL AND v.id IS NULL
    UNION ALL
    SELECT 'publication_poi', v.id FROM content.poi_publication_versions v LEFT JOIN content.pois p ON p.id=v.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'publication_city', v.id FROM content.poi_publication_versions v LEFT JOIN content.cities c ON c.id=v.city_id AND c.deleted_at IS NULL WHERE c.id IS NULL
    UNION ALL
    SELECT 'import_batch_source', b.id FROM content.poi_import_batches b LEFT JOIN content.poi_import_batches source ON source.id=b.source_batch_id WHERE b.source_batch_id IS NOT NULL AND source.id IS NULL
    UNION ALL
    SELECT 'import_job', b.id FROM content.poi_import_batches b LEFT JOIN platform.jobs j ON j.id=b.job_id AND j.kind='poi_import.process' AND j.dedupe_key=b.id::text || ':' || b.parser_version WHERE b.job_id IS NOT NULL AND j.id IS NULL
    UNION ALL
    SELECT 'process_job_batch', j.id FROM platform.jobs j LEFT JOIN content.poi_import_batches b ON j.dedupe_key=b.id::text || ':' || b.parser_version WHERE j.kind='poi_import.process' AND b.id IS NULL
    UNION ALL
    SELECT 'import_record_batch', r.id FROM content.poi_import_records r LEFT JOIN content.poi_import_batches b ON b.id=r.batch_id WHERE b.id IS NULL
    UNION ALL
    SELECT 'import_record_poi', r.id FROM content.poi_import_records r LEFT JOIN content.pois p ON p.id=r.linked_poi_id AND p.deleted_at IS NULL WHERE r.linked_poi_id IS NOT NULL AND p.id IS NULL
    UNION ALL
    SELECT 'import_match_record', m.id FROM content.poi_import_matches m LEFT JOIN content.poi_import_records r ON r.id=m.record_id WHERE r.id IS NULL
    UNION ALL
    SELECT 'import_match_poi', m.id FROM content.poi_import_matches m LEFT JOIN content.pois p ON p.id=m.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'import_change_record', c.id FROM content.poi_import_field_changes c LEFT JOIN content.poi_import_records r ON r.id=c.record_id WHERE r.id IS NULL
    UNION ALL
    SELECT 'import_change_poi', c.id FROM content.poi_import_field_changes c LEFT JOIN content.pois p ON p.id=c.poi_id AND p.deleted_at IS NULL WHERE p.id IS NULL
    UNION ALL
    SELECT 'outbox_aggregate', e.id
    FROM platform.outbox_events e
    WHERE (e.aggregate_kind='poi' AND NOT EXISTS (SELECT 1 FROM content.pois p WHERE p.id=e.aggregate_id AND p.deleted_at IS NULL))
       OR (e.aggregate_kind='poi_import_batch' AND NOT EXISTS (SELECT 1 FROM content.poi_import_batches b WHERE b.id=e.aggregate_id))
    UNION ALL
    SELECT 'actor_reference', s.id FROM content.poi_status_log s
    WHERE (s.actor_id IS NULL) <> (NULLIF(btrim(s.actor_name),'') IS NULL)
    UNION ALL
    SELECT 'actor_reference', a.id FROM platform.audit_log a
    WHERE (a.actor_id IS NULL) <> (NULLIF(btrim(a.actor_name),'') IS NULL)
), numbered AS (
    SELECT family, source_id,
           count(*) OVER (PARTITION BY family)::bigint AS total_count,
           row_number() OVER (PARTITION BY family ORDER BY source_id) AS sample_rank
    FROM orphan_refs
)
SELECT family, max(total_count)::bigint AS total_count,
       array_agg(source_id ORDER BY source_id) FILTER (WHERE sample_rank <= (sqlc.arg(sample_limit)::integer))::uuid[] AS sample_ids
FROM numbered
GROUP BY family
ORDER BY family;
