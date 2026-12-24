ALTER TABLE ticket_auto_replies
    ADD COLUMN IF NOT EXISTS attachments TEXT NOT NULL DEFAULT '';
