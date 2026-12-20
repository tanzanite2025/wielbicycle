ALTER TABLE shipping_carrier_services
    DROP CONSTRAINT IF EXISTS fk_shipping_carrier_services_legacycarrier_channel,
    DROP CONSTRAINT IF EXISTS fk_shipping_carrier_services_fpx_channel,
    DROP CONSTRAINT IF EXISTS chk_shipping_carrier_services_single_published_collection;

DROP INDEX IF EXISTS idx_shipping_carrier_services_legacycarrier_channel_id;

ALTER TABLE shipping_carrier_services
    DROP COLUMN IF EXISTS fpx_channel_id,
    DROP COLUMN IF EXISTS legacycarrier_channel_id;

DROP TABLE IF EXISTS shipping_legacycarrier_api_configs;
DROP TABLE IF EXISTS shipping_legacycarrier_channels;
DROP TABLE IF EXISTS shipping_fpx_api_configs;
DROP TABLE IF EXISTS shipping_fpx_channels;
