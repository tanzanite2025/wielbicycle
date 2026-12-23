DROP INDEX IF EXISTS uq_cart_items_identity;

ALTER TABLE cart_items
    ADD COLUMN configuration JSONB NOT NULL
        DEFAULT '{"schema_version":1,"selections":[]}'::jsonb,
    ADD COLUMN configuration_hash CHAR(64) NOT NULL
        DEFAULT '49aaaf6402be0bdf1a77fbed39f489bd4b6f3e6364e8aca69b5c49db4899a9a1';

ALTER TABLE cart_items
    ALTER COLUMN variant_id DROP NOT NULL;

CREATE UNIQUE INDEX uq_cart_items_identity
    ON cart_items(cart_id, product_id, variant_id, configuration_hash);
