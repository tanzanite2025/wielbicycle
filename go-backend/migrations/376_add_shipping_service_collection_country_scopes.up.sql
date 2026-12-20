ALTER TABLE shipping_legacycarrier_channels
    ADD COLUMN IF NOT EXISTS countries TEXT NOT NULL DEFAULT '[]';

ALTER TABLE shipping_legacyprovider_published_channels
    ADD COLUMN IF NOT EXISTS countries TEXT NOT NULL DEFAULT '[]';
