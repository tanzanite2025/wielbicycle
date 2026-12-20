ALTER TABLE shipping_templates
    ADD COLUMN IF NOT EXISTS country_codes TEXT NOT NULL DEFAULT '[]';

UPDATE shipping_templates AS template
SET country_codes = COALESCE(
    NULLIF(NULLIF(BTRIM(route_aggregate.countries), ''), '[]')::jsonb,
    (
        SELECT jsonb_agg(DISTINCT country_code ORDER BY country_code)
        FROM shipping_route_group_carrier_services AS membership
        JOIN shipping_carrier_services AS carrier_service
          ON carrier_service.id = membership.carrier_service_id
        CROSS JOIN LATERAL jsonb_array_elements_text(
            COALESCE(NULLIF(BTRIM(carrier_service.countries), ''), '[]')::jsonb
        ) AS countries(country_code)
        WHERE membership.route_group_id = template.route_group_id
    ),
    '[]'::jsonb
)::text
FROM shipping_route_groups AS route_aggregate
WHERE template.route_group_id = route_aggregate.id
  AND template.deleted_at IS NULL
  AND template.template_kind <> 'system_free_shipping';

ALTER TABLE shipping_templates
    DROP CONSTRAINT IF EXISTS fk_shipping_templates_route_group;

UPDATE shipping_templates
SET route_group_id = NULL
WHERE template_kind <> 'system_free_shipping';
