ALTER TABLE product_media
    DROP CONSTRAINT IF EXISTS product_media_no_template_option_check,
    DROP CONSTRAINT IF EXISTS fk_product_media_variant_option_value;

DROP INDEX IF EXISTS idx_product_media_variant_option_value_id;

ALTER TABLE product_media
    DROP COLUMN IF EXISTS variant_option_value_id;

DROP INDEX IF EXISTS idx_product_media_type_role;
DROP INDEX IF EXISTS idx_product_media_role;

ALTER TABLE product_media
    DROP COLUMN IF EXISTS role;
