ALTER TABLE shipping_legacyprovider_published_channels
    DROP COLUMN IF EXISTS countries;

ALTER TABLE shipping_legacycarrier_channels
    DROP COLUMN IF EXISTS countries;
