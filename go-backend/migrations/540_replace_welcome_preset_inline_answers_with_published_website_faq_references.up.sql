-- Keep the previous selection metadata for a conditional downgrade. No chat text is stored here.
CREATE TABLE IF NOT EXISTS welcome_faq_reference_migration_540_changes (
    record_kind text NOT NULL,
    record_id bigint NOT NULL,
    previous_faqs jsonb NOT NULL,
    selected_ids jsonb NOT NULL,
    PRIMARY KEY (record_kind, record_id)
);

-- These page and order pairs are the multilingual catalog slots seeded by the FAQ migrations.
WITH topics(position, page_id, sort_order) AS (VALUES
    (1, 'guides-wheelset-buyers', 110),
    (2, 'guides-wheelset-buyers', 130),
    (3, 'guides-tireguides-how-to-choose-tire', 110),
    (4, 'support-warranty', 110)
), available AS (
    SELECT f.locale, t.position, min(f.id) AS faq_id
    FROM topics t JOIN faqs f ON f.page_id = t.page_id AND f."order" = t.sort_order
    WHERE f.status = 'published' AND f.deleted_at IS NULL
      AND NOT EXISTS (SELECT 1 FROM faq_pages p WHERE p.locale = f.locale AND p.page_id = f.page_id
                      AND p.deleted_at IS NULL AND (p.status <> 'active' OR p.route_status IN ('stale', 'missing')))
    GROUP BY f.locale, t.position HAVING count(*) = 1
), selected AS (
    SELECT locale, jsonb_agg(faq_id::text ORDER BY position) AS ids FROM available GROUP BY locale
), previous_presets AS (
    SELECT 'rule' AS kind, id, locale, metadata::jsonb AS data FROM ticket_auto_replies
    WHERE type = 'welcome' AND metadata LIKE '%wiel_welcome_faq_539%'
    UNION ALL
    SELECT 'message', id, metadata::jsonb->>'_locale', metadata::jsonb FROM ticket_messages
    WHERE is_staff AND metadata LIKE '%wiel_welcome_faq_539%'
)
INSERT INTO welcome_faq_reference_migration_540_changes (record_kind, record_id, previous_faqs, selected_ids)
SELECT kind, id, data->'welcome_faqs', coalesce(selected.ids, '[]'::jsonb)
FROM previous_presets LEFT JOIN selected USING (locale)
WHERE data->>'_preset' = 'wiel_welcome_faq_539' AND data ? 'welcome_faqs'
  AND NOT data ?| ARRAY['faq_id', 'welcome_faq_ids']
ON CONFLICT DO NOTHING;

UPDATE ticket_auto_replies r
SET metadata = ((nullif(r.metadata, '')::jsonb - 'welcome_faqs') || jsonb_build_object('welcome_faq_ids', c.selected_ids))::text
FROM welcome_faq_reference_migration_540_changes c
WHERE c.record_kind = 'rule' AND c.record_id = r.id AND nullif(r.metadata, '')::jsonb->'welcome_faqs' = c.previous_faqs;

-- The existing chat cooldown lookup uses compact _dedupe_key and _rule_id fields.
UPDATE ticket_messages m
SET metadata = replace(replace(((nullif(m.metadata, '')::jsonb - 'welcome_faqs') || jsonb_build_object('welcome_faq_ids', c.selected_ids))::text,
                               '"_dedupe_key": ', '"_dedupe_key":'), '"_rule_id": ', '"_rule_id":')
FROM welcome_faq_reference_migration_540_changes c
WHERE c.record_kind = 'message' AND c.record_id = m.id AND nullif(m.metadata, '')::jsonb->'welcome_faqs' = c.previous_faqs;
