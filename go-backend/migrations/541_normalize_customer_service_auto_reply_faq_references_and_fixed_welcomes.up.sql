-- Keep selected FAQ identities relational and preserve display order.
CREATE TABLE IF NOT EXISTS ticket_auto_reply_faqs (
    auto_reply_rule_id BIGINT NOT NULL REFERENCES ticket_auto_replies(id) ON DELETE CASCADE,
    faq_id BIGINT NOT NULL REFERENCES faqs(id) ON DELETE CASCADE,
    position INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (auto_reply_rule_id, faq_id),
    CONSTRAINT uq_ticket_auto_reply_faq_position UNIQUE (auto_reply_rule_id, position)
);

CREATE INDEX IF NOT EXISTS idx_ticket_auto_reply_faqs_faq_id
    ON ticket_auto_reply_faqs(faq_id);

CREATE OR REPLACE FUNCTION migration_541_safe_auto_reply_metadata_jsonb(raw_metadata TEXT)
RETURNS JSONB
LANGUAGE plpgsql
IMMUTABLE
AS $$
BEGIN
    IF NULLIF(BTRIM(raw_metadata), '') IS NULL THEN
        RETURN '{}'::jsonb;
    END IF;
    RETURN raw_metadata::jsonb;
EXCEPTION WHEN OTHERS THEN
    RETURN NULL;
END;
$$;

-- Import the existing welcome selection and keyword FAQ references before
-- removing their duplicated FAQ content from rule metadata.
WITH rule_metadata AS (
    SELECT
        rule.id,
        rule.type,
        rule.locale,
        rule.message_type,
        COALESCE(migration_541_safe_auto_reply_metadata_jsonb(rule.metadata), '{}'::jsonb) AS metadata
    FROM ticket_auto_replies AS rule
), welcome_faq_selections AS (
    SELECT
        rule.id AS auto_reply_rule_id,
        rule.locale,
        selection.value AS faq_id_text,
        (selection.position - 1)::INTEGER AS position
    FROM rule_metadata AS rule
    CROSS JOIN LATERAL jsonb_array_elements_text(
        CASE
            WHEN jsonb_typeof(rule.metadata -> 'welcome_faq_ids') = 'array'
                THEN rule.metadata -> 'welcome_faq_ids'
            ELSE '[]'::jsonb
        END
    ) WITH ORDINALITY AS selection(value, position)
    WHERE rule.type = 'welcome'
), keyword_faq_selections AS (
    SELECT
        rule.id AS auto_reply_rule_id,
        rule.locale,
        NULLIF(rule.metadata ->> 'faq_id', '') AS faq_id_text,
        0 AS position
    FROM rule_metadata AS rule
    WHERE rule.type = 'keyword' AND rule.message_type = 'faq'
), welcome_inline_faq_candidates AS (
    SELECT
        rule.id AS auto_reply_rule_id,
        rule.locale,
        faq.id::TEXT AS faq_id_text,
        (selection.position - 1)::INTEGER AS position,
        COUNT(faq.id) OVER (PARTITION BY rule.id, selection.position) AS match_count
    FROM rule_metadata AS rule
    CROSS JOIN LATERAL jsonb_array_elements(
        CASE
            WHEN jsonb_typeof(rule.metadata -> 'welcome_faqs') = 'array'
                THEN rule.metadata -> 'welcome_faqs'
            ELSE '[]'::jsonb
        END
    ) WITH ORDINALITY AS selection(value, position)
    JOIN faqs AS faq
        ON faq.locale = rule.locale
       AND faq.question = selection.value ->> 'question'
       AND faq.status = 'published'
       AND faq.deleted_at IS NULL
    WHERE rule.type = 'welcome'
      AND jsonb_typeof(rule.metadata -> 'welcome_faq_ids') IS DISTINCT FROM 'array'
), welcome_inline_faq_selections AS (
    SELECT auto_reply_rule_id, locale, faq_id_text, position
    FROM welcome_inline_faq_candidates
    WHERE match_count = 1
), candidate_references AS (
    SELECT * FROM welcome_faq_selections
    UNION ALL
    SELECT * FROM welcome_inline_faq_selections
    UNION ALL
    SELECT * FROM keyword_faq_selections
)
INSERT INTO ticket_auto_reply_faqs (auto_reply_rule_id, faq_id, position)
SELECT
    candidate.auto_reply_rule_id,
    faq.id,
    candidate.position
FROM candidate_references AS candidate
JOIN faqs AS faq
    ON faq.id = CASE
        WHEN candidate.faq_id_text ~ '^[1-9][0-9]{0,9}$' THEN candidate.faq_id_text::BIGINT
        ELSE NULL
    END
   AND faq.locale = candidate.locale
   AND faq.status = 'published'
   AND faq.deleted_at IS NULL
WHERE candidate.faq_id_text ~ '^[1-9][0-9]{0,9}$'
  AND NOT EXISTS (
      SELECT 1
      FROM faq_pages AS page
      WHERE page.page_id = faq.page_id
        AND page.locale = faq.locale
        AND page.deleted_at IS NULL
        AND (page.status <> 'active' OR page.route_status IN ('stale', 'missing'))
  )
ON CONFLICT DO NOTHING;

-- The selected FAQ is the source of current question and answer content.
-- Existing messages retain their sent snapshot in ticket_messages.metadata.
UPDATE ticket_auto_replies AS rule
SET reply_message = ''
WHERE rule.type = 'keyword'
  AND rule.message_type = 'faq'
  AND migration_541_safe_auto_reply_metadata_jsonb(rule.metadata) ->> 'question' IS NOT NULL
  AND BTRIM(rule.reply_message) = BTRIM(migration_541_safe_auto_reply_metadata_jsonb(rule.metadata) ->> 'question');

UPDATE ticket_auto_replies AS rule
SET metadata = ''
WHERE rule.type = 'keyword'
  AND rule.message_type = 'faq'
  AND migration_541_safe_auto_reply_metadata_jsonb(rule.metadata) IS NOT NULL;

UPDATE ticket_auto_replies AS rule
SET metadata = CASE
    WHEN NOT EXISTS (
        SELECT 1
        FROM jsonb_array_elements(
            CASE
                WHEN jsonb_typeof(migration_541_safe_auto_reply_metadata_jsonb(rule.metadata) -> 'welcome_faqs') = 'array'
                    THEN migration_541_safe_auto_reply_metadata_jsonb(rule.metadata) -> 'welcome_faqs'
                ELSE '[]'::jsonb
            END
        ) AS old_faq(value)
        WHERE (
            SELECT COUNT(*)
            FROM faqs AS faq
            WHERE faq.locale = rule.locale
              AND faq.question = old_faq.value ->> 'question'
              AND faq.status = 'published'
              AND faq.deleted_at IS NULL
              AND NOT EXISTS (
                  SELECT 1
                  FROM faq_pages AS page
                  WHERE page.page_id = faq.page_id
                    AND page.locale = faq.locale
                    AND page.deleted_at IS NULL
                    AND (page.status <> 'active' OR page.route_status IN ('stale', 'missing'))
              )
        ) <> 1
    ) THEN migration_541_safe_auto_reply_metadata_jsonb(rule.metadata)
        - ARRAY['welcome_faq_ids', 'welcome_faqs', '_preset']
    ELSE migration_541_safe_auto_reply_metadata_jsonb(rule.metadata)
        - ARRAY['welcome_faq_ids', '_preset']
END::text
WHERE rule.type = 'welcome'
  AND migration_541_safe_auto_reply_metadata_jsonb(rule.metadata) IS NOT NULL
;

-- A keyword FAQ without a valid published reference cannot send safely.
UPDATE ticket_auto_replies AS rule
SET is_active = FALSE
WHERE rule.type = 'keyword'
  AND rule.message_type = 'faq'
  AND NOT EXISTS (
      SELECT 1
      FROM ticket_auto_reply_faqs AS selected_faq
      WHERE selected_faq.auto_reply_rule_id = rule.id
  );

-- Preserve obsolete scoped and duplicate welcome records for rollback and
-- audit while leaving one fixed, unscoped row per storefront language.
WITH ranked_default_welcomes AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY locale
            ORDER BY is_active DESC, priority DESC, updated_at DESC, id ASC
        ) AS row_number
    FROM ticket_auto_replies
    WHERE type = 'welcome'
      AND COALESCE(BTRIM(agent_id), '') = ''
      AND group_id IS NULL
      AND locale IN (
          'en', 'zh_cn', 'fr', 'de', 'es', 'ja', 'ko', 'it', 'pt', 'ru',
          'ar', 'nl', 'tr', 'id', 'th', 'sv', 'da', 'fi', 'hi', 'ms'
      )
)
UPDATE ticket_auto_replies AS rule
SET type = 'legacy_welcome_541'
WHERE rule.type = 'welcome'
  AND (
      COALESCE(BTRIM(rule.agent_id), '') <> ''
      OR rule.group_id IS NOT NULL
      OR rule.locale NOT IN (
          'en', 'zh_cn', 'fr', 'de', 'es', 'ja', 'ko', 'it', 'pt', 'ru',
          'ar', 'nl', 'tr', 'id', 'th', 'sv', 'da', 'fi', 'hi', 'ms'
      )
      OR rule.id IN (SELECT id FROM ranked_default_welcomes WHERE row_number > 1)
  );

CREATE UNIQUE INDEX IF NOT EXISTS uq_ticket_auto_replies_one_welcome_per_locale
    ON ticket_auto_replies(locale)
    WHERE type = 'welcome';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'ck_ticket_auto_replies_welcome_supported_locale'
          AND conrelid = 'ticket_auto_replies'::regclass
    ) THEN
        ALTER TABLE ticket_auto_replies
            ADD CONSTRAINT ck_ticket_auto_replies_welcome_supported_locale
            CHECK (
                type <> 'welcome'
                OR locale IN (
                    'en', 'zh_cn', 'fr', 'de', 'es', 'ja', 'ko', 'it', 'pt', 'ru',
                    'ar', 'nl', 'tr', 'id', 'th', 'sv', 'da', 'fi', 'hi', 'ms'
                )
            );
    END IF;
END $$;

DROP FUNCTION migration_541_safe_auto_reply_metadata_jsonb(TEXT);
