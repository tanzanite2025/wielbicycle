-- The shared message read flag can predate this migration and holds live data.
-- Only untouched rules created by this preset are eligible for removal.
DELETE FROM ticket_auto_replies
WHERE type = 'welcome' AND updated_at = created_at
  AND strpos(metadata, '"_preset": "wiel_welcome_faq_539"') > 0;
