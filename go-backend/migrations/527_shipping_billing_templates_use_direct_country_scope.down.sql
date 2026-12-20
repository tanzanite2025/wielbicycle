ALTER TABLE shipping_templates
    DROP COLUMN IF EXISTS country_codes;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_shipping_templates_route_group'
    ) THEN
        ALTER TABLE shipping_templates
            ADD CONSTRAINT fk_shipping_templates_route_group
            FOREIGN KEY (route_group_id) REFERENCES shipping_route_groups(id)
            ON UPDATE CASCADE ON DELETE RESTRICT;
    END IF;
END $$;
