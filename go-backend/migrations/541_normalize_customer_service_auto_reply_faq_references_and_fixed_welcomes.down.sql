DROP INDEX IF EXISTS uq_ticket_auto_replies_one_welcome_per_locale;

ALTER TABLE ticket_auto_replies
    DROP CONSTRAINT IF EXISTS ck_ticket_auto_replies_welcome_supported_locale;

-- Restore the previous metadata contract from the relational FAQ selection.
UPDATE ticket_auto_replies AS rule
SET metadata = jsonb_set(
    COALESCE(NULLIF(rule.metadata, '')::jsonb, '{}'::jsonb),
    '{welcome_faq_ids}',
    selected_faqs.ids,
    TRUE
)::text
FROM (
    SELECT
        auto_reply_rule_id,
        jsonb_agg(faq_id::text ORDER BY position, faq_id) AS ids
    FROM ticket_auto_reply_faqs
    GROUP BY auto_reply_rule_id
) AS selected_faqs
WHERE rule.id = selected_faqs.auto_reply_rule_id
  AND rule.type = 'welcome';

UPDATE ticket_auto_replies AS rule
SET metadata = jsonb_build_object(
        'faq_id', faq.id::text,
        'page_id', faq.page_id,
        'page_title', faq.page_id,
        'locale', faq.locale,
        'question', faq.question,
        'answer_excerpt', faq.answer,
        'url', '/support/faqs?page=' || faq.page_id || '&faq=' || faq.id::text,
        'answer_image_url', faq.answer_image_url,
        'answer_image_alt', faq.answer_image_alt,
        'answer_image_width', faq.answer_image_width,
        'answer_image_height', faq.answer_image_height
    )::text,
    reply_message = CASE
        WHEN BTRIM(rule.reply_message) = '' THEN faq.question
        ELSE rule.reply_message
    END
FROM ticket_auto_reply_faqs AS selected_faq
JOIN faqs AS faq ON faq.id = selected_faq.faq_id
WHERE rule.id = selected_faq.auto_reply_rule_id
  AND rule.type = 'keyword'
  AND rule.message_type = 'faq';

UPDATE ticket_auto_replies
SET type = 'welcome'
WHERE type = 'legacy_welcome_541';

DROP TABLE ticket_auto_reply_faqs;
