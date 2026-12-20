-- Recreates the empty LegacyProvider schema. Rows removed by the up migration cannot
-- be recovered by rolling this migration back.
CREATE TABLE IF NOT EXISTS shipping_legacyprovider_published_channels (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL DEFAULT 'production',
    product_code VARCHAR(80) NOT NULL,
    display_name VARCHAR(160) NOT NULL,
    package_type VARCHAR(80) NOT NULL DEFAULT '',
    max_weight_grams INTEGER NOT NULL DEFAULT 0,
    volumetric_divisor INTEGER NOT NULL DEFAULT 8000,
    notes TEXT NOT NULL DEFAULT '',
    countries TEXT NOT NULL DEFAULT '[]',
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    require_receiver_tax_number BOOLEAN NOT NULL DEFAULT FALSE,
    require_ioss BOOLEAN NOT NULL DEFAULT FALSE,
    require_eori BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_shipping_legacyprovider_channel_environment_product_code
    ON shipping_legacyprovider_published_channels (environment, product_code)
    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_shipping_legacyprovider_channels_enabled
    ON shipping_legacyprovider_published_channels (enabled);

CREATE TABLE IF NOT EXISTS shipping_legacyprovider_api_configs (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL DEFAULT 'fat' UNIQUE,
    endpoint VARCHAR(500) NOT NULL,
    user_id_encrypted TEXT NOT NULL DEFAULT '',
    api_token_encrypted TEXT NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS shipping_legacyprovider_product_catalog_entries (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL,
    product_id VARCHAR(80) NOT NULL,
    name_ch VARCHAR(200) NOT NULL DEFAULT '',
    name_en VARCHAR(200) NOT NULL DEFAULT '',
    last_synced_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_legacyprovider_product_catalog_environment_product UNIQUE (environment, product_id)
);
CREATE INDEX IF NOT EXISTS idx_legacyprovider_product_catalog_environment
    ON shipping_legacyprovider_product_catalog_entries (environment);

CREATE TABLE IF NOT EXISTS shipping_legacyprovider_country_catalog_entries (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL,
    country_id VARCHAR(80) NOT NULL,
    country_code VARCHAR(16) NOT NULL,
    name_ch VARCHAR(200) NOT NULL DEFAULT '',
    name_en VARCHAR(200) NOT NULL DEFAULT '',
    last_synced_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_legacyprovider_country_catalog_environment_country UNIQUE (environment, country_id)
);
CREATE INDEX IF NOT EXISTS idx_legacyprovider_country_catalog_environment
    ON shipping_legacyprovider_country_catalog_entries (environment);

CREATE TABLE IF NOT EXISTS shipping_legacyprovider_warehouse_catalog_entries (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL,
    warehouse_code VARCHAR(80) NOT NULL,
    name VARCHAR(200) NOT NULL,
    area VARCHAR(200) NOT NULL DEFAULT '',
    last_synced_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_legacyprovider_warehouse_catalog_environment_code UNIQUE (environment, warehouse_code)
);
CREATE INDEX IF NOT EXISTS idx_legacyprovider_warehouse_catalog_environment
    ON shipping_legacyprovider_warehouse_catalog_entries (environment);

CREATE TABLE IF NOT EXISTS shipping_legacyprovider_waybills (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL,
    order_id BIGINT NOT NULL,
    order_number VARCHAR(80) NOT NULL,
    product_code VARCHAR(80) NOT NULL,
    channel_name VARCHAR(160) NOT NULL DEFAULT '',
    warehouse_code VARCHAR(80) NOT NULL,
    destination_country VARCHAR(16) NOT NULL,
    consignee_name VARCHAR(200) NOT NULL,
    declared_description VARCHAR(255) NOT NULL,
    total_quantity INTEGER NOT NULL,
    total_weight_grams INTEGER NOT NULL,
    waybill_number VARCHAR(100) NOT NULL,
    legacyprovider_order_number VARCHAR(100) NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'created',
    request_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    response_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    reference_number VARCHAR(100) NOT NULL DEFAULT '',
    official_status INTEGER NOT NULL DEFAULT 0,
    is_printed BOOLEAN NOT NULL DEFAULT FALSE,
    last_official_synced_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_shipping_legacyprovider_waybills_waybill_number UNIQUE (waybill_number)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_shipping_legacyprovider_waybill_environment_order_product
    ON shipping_legacyprovider_waybills (environment, order_id, product_code);
CREATE INDEX IF NOT EXISTS idx_shipping_legacyprovider_waybills_environment_status
    ON shipping_legacyprovider_waybills (environment, status);
CREATE INDEX IF NOT EXISTS idx_shipping_legacyprovider_waybills_order_number
    ON shipping_legacyprovider_waybills (order_number);
CREATE INDEX IF NOT EXISTS idx_shipping_legacyprovider_waybills_official_status
    ON shipping_legacyprovider_waybills (official_status);

CREATE TABLE IF NOT EXISTS shipping_legacyprovider_tracking_snapshots (
    id BIGSERIAL PRIMARY KEY,
    environment VARCHAR(16) NOT NULL,
    tracking_number VARCHAR(120) NOT NULL,
    waybill_number VARCHAR(120) NOT NULL,
    exchange_number VARCHAR(120) NOT NULL DEFAULT '',
    last_mile_carrier VARCHAR(160) NOT NULL DEFAULT '',
    last_mile_carrier_website VARCHAR(500) NOT NULL DEFAULT '',
    last_mile_carrier_contact_number VARCHAR(160) NOT NULL DEFAULT '',
    tracking_status VARCHAR(80) NOT NULL DEFAULT '',
    tracking_status_level1 VARCHAR(40) NOT NULL DEFAULT '',
    tracking_status_level2 VARCHAR(40) NOT NULL DEFAULT '',
    tracking_status_level3 VARCHAR(80) NOT NULL DEFAULT '',
    last_mile_tracking_expected BOOLEAN NOT NULL DEFAULT FALSE,
    origin_country VARCHAR(16) NOT NULL DEFAULT '',
    destination_country VARCHAR(16) NOT NULL DEFAULT '',
    latest_checkpoint_status VARCHAR(80) NOT NULL DEFAULT '',
    latest_checkpoint_time_stamp VARCHAR(80) NOT NULL DEFAULT '',
    checkpoints_data JSONB NOT NULL DEFAULT '[]'::jsonb,
    response_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_synced_at TIMESTAMPTZ NOT NULL,
    has_official_result BOOLEAN NOT NULL DEFAULT FALSE,
    polling_state VARCHAR(16) NOT NULL DEFAULT 'pending',
    next_sync_at TIMESTAMPTZ,
    last_polling_attempt_at TIMESTAMPTZ,
    polling_lease_token VARCHAR(64) NOT NULL DEFAULT '',
    polling_lease_until TIMESTAMPTZ,
    polling_failure_count INTEGER NOT NULL DEFAULT 0,
    last_polling_error VARCHAR(1000) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_legacyprovider_tracking_snapshot_environment CHECK (environment = 'production'),
    CONSTRAINT uq_legacyprovider_tracking_snapshot_environment_number UNIQUE (environment, tracking_number)
);
CREATE INDEX IF NOT EXISTS idx_legacyprovider_tracking_snapshots_status
    ON shipping_legacyprovider_tracking_snapshots (tracking_status);
CREATE INDEX IF NOT EXISTS idx_legacyprovider_tracking_snapshots_last_synced_at
    ON shipping_legacyprovider_tracking_snapshots (last_synced_at);
CREATE INDEX IF NOT EXISTS idx_legacyprovider_tracking_snapshots_polling_due
    ON shipping_legacyprovider_tracking_snapshots (polling_state, next_sync_at, polling_lease_until);
CREATE INDEX IF NOT EXISTS idx_legacyprovider_tracking_snapshots_has_official_result
    ON shipping_legacyprovider_tracking_snapshots (has_official_result);

ALTER TABLE shipping_carrier_services
    ADD COLUMN IF NOT EXISTS legacyprovider_published_channel_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_shipping_carrier_services_legacyprovider_channel_id
    ON shipping_carrier_services (legacyprovider_published_channel_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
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
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_shipping_carrier_services_single_published_collection'
          AND conrelid = 'shipping_carrier_services'::regclass
    ) THEN
        ALTER TABLE shipping_carrier_services
            ADD CONSTRAINT chk_shipping_carrier_services_single_published_collection
            CHECK (NOT (legacycarrier_channel_id IS NOT NULL AND legacyprovider_published_channel_id IS NOT NULL));
    END IF;
END $$;
