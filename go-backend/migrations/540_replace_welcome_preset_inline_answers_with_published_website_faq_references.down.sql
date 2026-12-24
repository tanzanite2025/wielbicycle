UPDATE ticket_auto_replies r
SET metadata = ((nullif(r.metadata, '')::jsonb - 'welcome_faq_ids') || jsonb_build_object('welcome_faqs', c.previous_faqs))::text
FROM welcome_faq_reference_migration_540_changes c
WHERE c.record_kind = 'rule' AND c.record_id = r.id AND nullif(r.metadata, '')::jsonb->'welcome_faq_ids' = c.selected_ids;

UPDATE ticket_messages m
SET metadata = replace(replace(((nullif(m.metadata, '')::jsonb - 'welcome_faq_ids') || jsonb_build_object('welcome_faqs', c.previous_faqs))::text,
                               '"_dedupe_key": ', '"_dedupe_key":'), '"_rule_id": ', '"_rule_id":')
FROM welcome_faq_reference_migration_540_changes c
WHERE c.record_kind = 'message' AND c.record_id = m.id AND nullif(m.metadata, '')::jsonb->'welcome_faq_ids' = c.selected_ids;

DROP TABLE welcome_faq_reference_migration_540_changes;
