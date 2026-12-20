ALTER TABLE shipping_carrier_services
    ADD COLUMN IF NOT EXISTS legacycarrier_channel_id BIGINT,
    ADD COLUMN IF NOT EXISTS legacyprovider_published_channel_id BIGINT;

CREATE INDEX IF NOT EXISTS idx_shipping_carrier_services_legacycarrier_channel_id
    ON shipping_carrier_services (legacycarrier_channel_id);

CREATE INDEX IF NOT EXISTS idx_shipping_carrier_services_legacyprovider_channel_id
    ON shipping_carrier_services (legacyprovider_published_channel_id);

-- Existing LEGACY_CARRIER and LegacyProvider routes were previously identified by carrier code
-- plus service code. Backfill only an unambiguous production collection row;
-- unmatched rows remain visible for repair but are closed by the ID-based
-- quote/public projections until an operator selects a collection record.
UPDATE shipping_carrier_services AS service
SET legacycarrier_channel_id = channel.id
FROM carriers AS carrier, shipping_legacycarrier_channels AS channel
WHERE service.legacycarrier_channel_id IS NULL
  AND service.legacyprovider_published_channel_id IS NULL
  AND UPPER(TRIM(carrier.code)) IN ('LEGACY_CARRIER', 'LEGACYCARRIER')
  AND carrier.id = service.carrier_id
  AND channel.environment = 'production'
  AND channel.deleted_at IS NULL
  AND UPPER(TRIM(channel.service_code)) = UPPER(TRIM(service.service_code));

UPDATE shipping_carrier_services AS service
SET legacyprovider_published_channel_id = channel.id
FROM carriers AS carrier, shipping_legacyprovider_published_channels AS channel
WHERE service.legacycarrier_channel_id IS NULL
  AND service.legacyprovider_published_channel_id IS NULL
  AND UPPER(TRIM(carrier.code)) = 'LEGACYPROVIDER'
  AND carrier.id = service.carrier_id
  AND channel.environment = 'production'
  AND channel.deleted_at IS NULL
  AND UPPER(TRIM(channel.product_code)) = UPPER(
        REGEXP_REPLACE(TRIM(service.service_code), '^LEGACYPROVIDER:', '', 'i')
    );

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_shipping_carrier_services_legacycarrier_channel'
          AND conrelid = 'shipping_carrier_services'::regclass
    ) THEN
        ALTER TABLE shipping_carrier_services
            ADD CONSTRAINT fk_shipping_carrier_services_legacycarrier_channel
            FOREIGN KEY (legacycarrier_channel_id)
            REFERENCES shipping_legacycarrier_channels(id)
            ON DELETE SET NULL;
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_shipping_carrier_services_legacyprovider_channel'
          AND conrelid = 'shipping_carrier_services'::regclass
    ) THEN
        ALTER TABLE shipping_carrier_services
            ADD CONSTRAINT fk_shipping_carrier_services_legacyprovider_channel
            FOREIGN KEY (legacyprovider_published_channel_id)
            REFERENCES shipping_legacyprovider_published_channels(id)
            ON DELETE SET NULL;
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'chk_shipping_carrier_services_single_published_collection'
          AND conrelid = 'shipping_carrier_services'::regclass
    ) THEN
        ALTER TABLE shipping_carrier_services
            ADD CONSTRAINT chk_shipping_carrier_services_single_published_collection
            CHECK (NOT (legacycarrier_channel_id IS NOT NULL AND legacyprovider_published_channel_id IS NOT NULL));
    END IF;
END $$;
