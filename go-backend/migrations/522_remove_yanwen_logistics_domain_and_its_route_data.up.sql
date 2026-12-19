-- Removes Yanwen credentials, waybills, tracking data, published catalogs,
-- carrier routes, and billing templates tied only to those routes.
DO $$
DECLARE
    yanwen_carrier_ids BIGINT[];
    yanwen_carrier_service_ids BIGINT[];
    yanwen_tracking_provider_ids BIGINT[];
    yanwen_only_route_group_ids BIGINT[];
    yanwen_only_template_ids BIGINT[];
BEGIN
    SELECT COALESCE(array_agg(id), ARRAY[]::BIGINT[])
    INTO yanwen_carrier_ids
    FROM carriers
    WHERE UPPER(TRIM(code)) = 'YANWEN';

    SELECT COALESCE(array_agg(id), ARRAY[]::BIGINT[])
    INTO yanwen_tracking_provider_ids
    FROM shipping_tracking_providers
    WHERE UPPER(TRIM(provider_code)) = 'YANWEN'
       OR provider_name ILIKE '%yanwen%'
       OR provider_name ILIKE '%燕文%';

    SELECT COALESCE(array_agg(service.id), ARRAY[]::BIGINT[])
    INTO yanwen_carrier_service_ids
    FROM shipping_carrier_services AS service
    LEFT JOIN carriers AS carrier ON carrier.id = service.carrier_id
    WHERE service.yanwen_published_channel_id IS NOT NULL
       OR UPPER(TRIM(service.service_code)) LIKE 'YANWEN:%'
       OR UPPER(TRIM(carrier.code)) = 'YANWEN';

    SELECT COALESCE(array_agg(route_group_id), ARRAY[]::BIGINT[])
    INTO yanwen_only_route_group_ids
    FROM (
        SELECT membership.route_group_id
        FROM shipping_route_group_carrier_services AS membership
        JOIN shipping_carrier_services AS service ON service.id = membership.carrier_service_id
        GROUP BY membership.route_group_id
        HAVING BOOL_OR(service.id = ANY(yanwen_carrier_service_ids))
           AND BOOL_AND(service.id = ANY(yanwen_carrier_service_ids) OR service.deleted_at IS NOT NULL)
    ) AS yanwen_only_route_groups;

    SELECT COALESCE(array_agg(id), ARRAY[]::BIGINT[])
    INTO yanwen_only_template_ids
    FROM shipping_templates
    WHERE route_group_id = ANY(yanwen_only_route_group_ids);

    DELETE FROM product_shipping_template_bindings
    WHERE shipping_template_id = ANY(yanwen_only_template_ids);

    DELETE FROM shipping_templates
    WHERE id = ANY(yanwen_only_template_ids);

    DELETE FROM shipping_route_group_carrier_services
    WHERE carrier_service_id = ANY(yanwen_carrier_service_ids);

    DELETE FROM shipping_route_groups
    WHERE id = ANY(yanwen_only_route_group_ids);

    DELETE FROM tracking_events AS tracking_event
    WHERE UPPER(TRIM(COALESCE(tracking_event.provider_carrier_code, ''))) = 'YANWEN'
       OR EXISTS (
            SELECT 1
            FROM shipping_tracking_shipments AS shipment
            WHERE shipment.order_id = tracking_event.order_id
              AND shipment.tracking_number = tracking_event.tracking_number
              AND (
                    shipment.tracking_provider_id = ANY(yanwen_tracking_provider_ids)
                 OR shipment.carrier_id = ANY(yanwen_carrier_ids)
                 OR shipment.carrier_service_id = ANY(yanwen_carrier_service_ids)
                 OR UPPER(TRIM(COALESCE(shipment.provider_carrier_code, ''))) = 'YANWEN'
              )
       );

    DELETE FROM shipping_tracking_shipments
    WHERE tracking_provider_id = ANY(yanwen_tracking_provider_ids)
       OR UPPER(TRIM(COALESCE(provider_carrier_code, ''))) = 'YANWEN'
       OR carrier_id = ANY(yanwen_carrier_ids)
       OR carrier_service_id = ANY(yanwen_carrier_service_ids);

    DELETE FROM shipping_tracking_carrier_mappings
    WHERE provider_id = ANY(yanwen_tracking_provider_ids)
       OR UPPER(TRIM(COALESCE(provider_carrier_code, ''))) = 'YANWEN'
       OR carrier_id = ANY(yanwen_carrier_ids)
       OR carrier_service_id = ANY(yanwen_carrier_service_ids);

    DELETE FROM shipping_carrier_services
    WHERE id = ANY(yanwen_carrier_service_ids);

    DELETE FROM shipping_tracking_providers
    WHERE id = ANY(yanwen_tracking_provider_ids);

    DELETE FROM carriers
    WHERE id = ANY(yanwen_carrier_ids);
END $$;

ALTER TABLE shipping_carrier_services
    DROP CONSTRAINT IF EXISTS fk_shipping_carrier_services_yanwen_channel,
    DROP CONSTRAINT IF EXISTS chk_shipping_carrier_services_single_published_collection;

DROP INDEX IF EXISTS idx_shipping_carrier_services_yanwen_channel_id;

ALTER TABLE shipping_carrier_services
    DROP COLUMN IF EXISTS yanwen_published_channel_id;

DROP TABLE IF EXISTS shipping_yanwen_tracking_snapshots;
DROP TABLE IF EXISTS shipping_yanwen_waybills;
DROP TABLE IF EXISTS shipping_yanwen_warehouse_catalog_entries;
DROP TABLE IF EXISTS shipping_yanwen_country_catalog_entries;
DROP TABLE IF EXISTS shipping_yanwen_product_catalog_entries;
DROP TABLE IF EXISTS shipping_yanwen_api_configs;
DROP TABLE IF EXISTS shipping_yanwen_published_channels;
