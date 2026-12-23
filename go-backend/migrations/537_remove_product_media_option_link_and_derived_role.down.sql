ALTER TABLE product_media
    ADD COLUMN role VARCHAR(32) NOT NULL DEFAULT 'gallery',
    ADD COLUMN variant_option_value_id BIGINT;

UPDATE product_media
SET role = CASE
    WHEN media_type = 'video' THEN 'video'
    WHEN is_primary THEN 'primary'
    ELSE 'gallery'
END;

CREATE INDEX idx_product_media_type_role
    ON product_media(media_type, role);
CREATE INDEX idx_product_media_role
    ON product_media(role);

ALTER TABLE product_media
    ADD CONSTRAINT fk_product_media_variant_option_value
        FOREIGN KEY (variant_option_value_id)
        REFERENCES product_variant_option_values(id)
        ON DELETE SET NULL,
    ADD CONSTRAINT product_media_no_template_option_check
        CHECK (variant_option_value_id IS NULL);

CREATE INDEX idx_product_media_variant_option_value_id
    ON product_media(variant_option_value_id);
