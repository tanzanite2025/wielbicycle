LOCK TABLE products, product_variants IN SHARE ROW EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM products p WHERE p.shipping_template_id IS NOT NULL
               AND NOT EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id = p.id AND v.deleted_at IS NULL)) THEN
        RAISE EXCEPTION 'Cannot move a product shipping template to SKUs when the product has no remaining SKU';
    END IF;
END $$;

CREATE TABLE product_shipping_template_bindings (
    id BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_id BIGINT NOT NULL CONSTRAINT shipping_template_binding_requires_sku CHECK (variant_id > 0) REFERENCES product_variants(id) ON DELETE CASCADE,
    shipping_template_id BIGINT NOT NULL REFERENCES shipping_templates(id) ON DELETE RESTRICT,
    priority INTEGER NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_product_shipping_template_bindings_variant_scope
    ON product_shipping_template_bindings (product_id, variant_id, shipping_template_id)
    WHERE variant_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_product_shipping_template_bindings_product
    ON product_shipping_template_bindings (product_id, enabled, priority DESC);
CREATE INDEX IF NOT EXISTS idx_product_shipping_template_bindings_variant
    ON product_shipping_template_bindings (variant_id, enabled, priority DESC);

INSERT INTO product_shipping_template_bindings (product_id, variant_id, shipping_template_id)
SELECT p.id, v.id, p.shipping_template_id FROM products p
JOIN product_variants v ON v.product_id = p.id AND v.deleted_at IS NULL
WHERE p.shipping_template_id IS NOT NULL;
ALTER TABLE products DROP COLUMN shipping_template_id;
