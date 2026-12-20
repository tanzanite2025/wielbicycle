LOCK TABLE products, product_variants, product_shipping_template_bindings IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE product_shipping_template_migration_summary ON COMMIT DROP AS
SELECT v.product_id,
       count(DISTINCT b.shipping_template_id) AS template_count,
       min(b.shipping_template_id) AS template_id,
       bool_or(b.id IS NULL) AS has_unconfigured_variant
FROM product_variants v
LEFT JOIN product_shipping_template_bindings b
       ON b.product_id = v.product_id AND b.variant_id = v.id
      AND b.enabled AND b.deleted_at IS NULL
WHERE v.deleted_at IS NULL
GROUP BY v.product_id;

DO $$
DECLARE conflicting_products text;
BEGIN
    SELECT string_agg(product_id::text, ', ' ORDER BY product_id)
      INTO conflicting_products
      FROM product_shipping_template_migration_summary
     WHERE template_count > 1 OR (template_count = 1 AND has_unconfigured_variant);
    IF conflicting_products IS NOT NULL THEN
        RAISE EXCEPTION 'Resolve inconsistent SKU shipping templates before migrating products: %', conflicting_products;
    END IF;
END $$;

ALTER TABLE products ADD COLUMN IF NOT EXISTS shipping_template_id bigint;
ALTER TABLE products ADD CONSTRAINT products_shipping_template_id_fkey
    FOREIGN KEY (shipping_template_id) REFERENCES shipping_templates(id) ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS idx_products_shipping_template_id ON products (shipping_template_id);

UPDATE products p SET shipping_template_id = summary.template_id
FROM product_shipping_template_migration_summary summary
WHERE p.id = summary.product_id AND summary.template_count = 1;

DROP TABLE product_shipping_template_bindings;
