CREATE TABLE volcengine_translation_monthly_quotas (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    character_limit BIGINT NOT NULL CHECK (character_limit > 0),
    start_date VARCHAR(10) NOT NULL,
    period_start VARCHAR(10) NOT NULL,
    used_characters BIGINT NOT NULL DEFAULT 0 CHECK (used_characters >= 0)
);
