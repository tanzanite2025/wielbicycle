-- Image replies used the rule attachment list and image-only metadata.
-- Convert rules with text to text replies and disable rules that would become empty.
UPDATE ticket_auto_replies
SET is_active = CASE
        WHEN message_type = 'image' AND BTRIM(COALESCE(reply_message, '')) = '' THEN FALSE
        ELSE is_active
    END,
    message_type = CASE
        WHEN message_type = 'image' THEN 'text'
        ELSE message_type
    END,
    metadata = CASE
        WHEN message_type = 'image' THEN ''
        ELSE metadata
    END;

ALTER TABLE ticket_auto_replies
    DROP COLUMN IF EXISTS attachments;
