ALTER TABLE shipping_templates
    DROP CONSTRAINT IF EXISTS fk_shipping_templates_route_group;

DROP INDEX IF EXISTS idx_shipping_templates_route_group_id;

ALTER TABLE shipping_templates
    DROP COLUMN IF EXISTS route_group_id;
