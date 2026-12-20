CREATE TABLE IF NOT EXISTS shipping_legacycarrier_channels (
    id BIGSERIAL PRIMARY KEY,
    service_code VARCHAR(80) NOT NULL,
    display_name VARCHAR(160) NOT NULL,
    max_length_cm NUMERIC(10,2) NOT NULL DEFAULT 0,
    max_width_cm NUMERIC(10,2) NOT NULL DEFAULT 0,
    max_height_cm NUMERIC(10,2) NOT NULL DEFAULT 0,
    volumetric_divisor INTEGER NOT NULL DEFAULT 6000,
    max_weight_grams INTEGER NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    countries TEXT NOT NULL DEFAULT '[]',
    environment VARCHAR(16) NOT NULL DEFAULT 'production',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS shipping_legacycarrier_api_configs (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL DEFAULT 'production' UNIQUE,
    endpoint VARCHAR(500) NOT NULL,
    app_key_encrypted TEXT NOT NULL DEFAULT '',
    app_secret_encrypted TEXT NOT NULL DEFAULT '',
    access_token_encrypted TEXT NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    last_sync_status VARCHAR(32) NOT NULL DEFAULT '',
    last_synced_at TIMESTAMPTZ,
    last_error VARCHAR(500) NOT NULL DEFAULT '',
    last_sync_scanned INTEGER NOT NULL DEFAULT 0,
    last_sync_added INTEGER NOT NULL DEFAULT 0,
    last_sync_updated INTEGER NOT NULL DEFAULT 0,
    last_sync_preserved_enabled INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE shipping_carrier_services
    ADD COLUMN IF NOT EXISTS legacycarrier_channel_id BIGINT;

CREATE INDEX IF NOT EXISTS idx_shipping_carrier_services_legacycarrier_channel_id
    ON shipping_carrier_services (legacycarrier_channel_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_shipping_legacycarrier_channel_environment_service_code
    ON shipping_legacycarrier_channels (environment, service_code)
    WHERE deleted_at IS NULL;

ALTER TABLE shipping_carrier_services
    ADD CONSTRAINT fk_shipping_carrier_services_legacycarrier_channel
    FOREIGN KEY (legacycarrier_channel_id) REFERENCES shipping_legacycarrier_channels(id) ON DELETE SET NULL;
