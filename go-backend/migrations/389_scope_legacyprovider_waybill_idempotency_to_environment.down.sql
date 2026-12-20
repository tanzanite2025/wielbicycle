DO $$
BEGIN
    IF EXISTS (
        SELECT order_id, product_code
        FROM shipping_legacyprovider_waybills
        GROUP BY order_id, product_code
        HAVING COUNT(*) > 1
    ) THEN
        RAISE EXCEPTION 'cannot remove LegacyProvider waybill environment idempotency while cross-environment duplicates exist';
    END IF;
END $$;

DROP INDEX IF EXISTS idx_shipping_legacyprovider_waybill_environment_order_product;

ALTER TABLE shipping_legacyprovider_waybills
    ADD CONSTRAINT uq_shipping_legacyprovider_waybills_order_product UNIQUE (order_id, product_code);
