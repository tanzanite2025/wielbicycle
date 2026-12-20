ALTER TABLE shipping_templates
    ADD COLUMN IF NOT EXISTS route_group_id BIGINT;

CREATE INDEX IF NOT EXISTS idx_shipping_templates_route_group_id
    ON shipping_templates (route_group_id);
