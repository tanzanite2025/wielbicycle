DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM shipping_legacycarrier_channels
        WHERE environment = 'test'
          AND deleted_at IS NULL
    ) THEN
        RAISE EXCEPTION 'cannot remove LEGACY_CARRIER channel environments while active test channels exist';
    END IF;
END $$;

DROP INDEX IF EXISTS idx_shipping_legacycarrier_channel_environment_service_code;

ALTER TABLE shipping_legacycarrier_channels
    DROP COLUMN IF EXISTS environment;

CREATE UNIQUE INDEX IF NOT EXISTS idx_shipping_legacycarrier_channel_service_code
    ON shipping_legacycarrier_channels (service_code)
    WHERE deleted_at IS NULL;
