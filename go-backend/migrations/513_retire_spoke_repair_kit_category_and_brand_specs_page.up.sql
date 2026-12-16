LOCK TABLE
    product_categories,
    products,
    product_variants,
    order_items,
    product_custom_option_policies,
    product_variant_option_values,
    product_spoke_repair_kit_models,
    product_specification_templates,
    product_spec_definitions,
    product_spec_option_items,
    product_spec_values,
    quick_buy_step_product_specification_templates,
    quick_buy_step_filters,
    product_category_translations,
    quick_buy_step_product_categories,
    cart_items,
    quick_buy_session_items,
    product_quality_requirement_rules,
    reviews,
    review_helpful,
    wishlist_items,
    faq_pages,
    faqs,
    storefront_route_catalog_entries,
    storefront_redirect_rules,
    storefront_url_issue_events,
    storefront_url_issues,
    preflight_content_link_runs,
    preflight_content_link_issues,
    site_quality_targets,
    site_quality_runs,
    site_quality_runs_archive,
    site_quality_findings
IN SHARE ROW EXCLUSIVE MODE;

CREATE OR REPLACE FUNCTION protect_system_product_category_identity_and_enabled_state()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    protected_system_category_slugs CONSTANT TEXT[] := ARRAY[
        'wheelset',
        'wheel-components',
        'carbon-rim',
        'tire',
        'spokes',
        'spoke-nipples',
        'carbon-spokes',
        'hub'
    ];
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = ANY(protected_system_category_slugs) THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'System product category % cannot be deleted', OLD.slug USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'System product category % identity cannot be changed', OLD.slug USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF LOWER(BTRIM(NEW.slug)) = 'spoke-repair-kits' THEN
        RAISE EXCEPTION 'Product category % has been removed', NEW.slug USING ERRCODE = '23514';
    END IF;

    IF NEW.slug = ANY(protected_system_category_slugs) AND NOT NEW.is_enabled THEN
        RAISE EXCEPTION 'System product category % must remain enabled', NEW.slug USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION validate_system_product_category_paths()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    protected_system_category_slugs CONSTANT TEXT[] := ARRAY[
        'wheelset',
        'wheel-components',
        'carbon-rim',
        'tire',
        'spokes',
        'spoke-nipples',
        'carbon-spokes',
        'hub'
    ];
    invalid_system_category_slug TEXT;
BEGIN
    WITH RECURSIVE system_category_paths AS (
        SELECT
            category.id AS category_id,
            category.id AS ancestor_id,
            category.parent_id AS ancestor_parent_id,
            category.depth AS ancestor_depth,
            ARRAY[category.id] AS ancestor_ids,
            1 AS path_length,
            TRUE AS edges_valid
        FROM product_categories category
        WHERE category.slug = ANY(protected_system_category_slugs)

        UNION ALL

        SELECT
            path.category_id,
            parent.id,
            parent.parent_id,
            parent.depth,
            path.ancestor_ids || parent.id,
            path.path_length + 1,
            path.edges_valid AND path.ancestor_depth = parent.depth + 1
        FROM system_category_paths path
        JOIN product_categories parent ON parent.id = path.ancestor_parent_id
        WHERE path.path_length <= 5
          AND NOT parent.id = ANY(path.ancestor_ids)
    ), valid_system_category_paths AS (
        SELECT category_id
        FROM system_category_paths
        GROUP BY category_id
        HAVING BOOL_AND(edges_valid)
           AND BOOL_OR(ancestor_parent_id IS NULL AND ancestor_depth = 1 AND path_length BETWEEN 1 AND 5)
    )
    SELECT category.slug INTO invalid_system_category_slug
    FROM product_categories category
    LEFT JOIN valid_system_category_paths path ON path.category_id = category.id
    WHERE category.slug = ANY(protected_system_category_slugs)
      AND path.category_id IS NULL
    LIMIT 1;

    IF invalid_system_category_slug IS NOT NULL THEN
        RAISE EXCEPTION 'System product category % must remain on a complete category path no deeper than five levels', invalid_system_category_slug USING ERRCODE = '23514';
    END IF;

    RETURN NULL;
END $$;

CREATE TEMP TABLE migration_513_spoke_repair_kit_category_ids
ON COMMIT DROP
AS
WITH RECURSIVE descendants(id) AS (
    SELECT id
    FROM product_categories
    WHERE slug = 'spoke-repair-kits'

    UNION

    SELECT child.id
    FROM product_categories child
    JOIN descendants parent ON parent.id = child.parent_id
)
SELECT id FROM descendants;

CREATE TEMP TABLE migration_513_spoke_repair_kit_template_ids
ON COMMIT DROP
AS
SELECT id
FROM product_specification_templates
WHERE slug = 'spoke_repair_kit';

CREATE TEMP TABLE migration_513_spoke_repair_kit_definition_ids
ON COMMIT DROP
AS
SELECT id
FROM product_spec_definitions
WHERE product_specification_template_id IN (
    SELECT id FROM migration_513_spoke_repair_kit_template_ids
);

CREATE TEMP TABLE migration_513_spoke_repair_kit_product_ids
ON COMMIT DROP
AS
WITH RECURSIVE repair_kit_products(id) AS (
    SELECT products.id
    FROM products
    WHERE products.product_category_id IN (
        SELECT id FROM migration_513_spoke_repair_kit_category_ids
    )
       OR EXISTS (
           SELECT 1
           FROM product_spoke_repair_kit_models model
           WHERE model.product_id = products.id
       )

    UNION

    SELECT child.id
    FROM products child
    JOIN repair_kit_products parent ON parent.id = child.parent_id
)
SELECT id FROM repair_kit_products;

CREATE TEMP TABLE migration_513_spoke_repair_kit_product_option_value_ids
ON COMMIT DROP
AS
SELECT id
FROM product_variant_option_values
WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

-- Keep catalog identities that existing orders or other products still reference.
-- Hide these rows and remove their repair-kit settings along with the category.
CREATE TEMP TABLE migration_513_repair_kit_products_required_by_existing_references
ON COMMIT DROP
AS
WITH RECURSIVE required_products(id) AS (
    SELECT variants.product_id
    FROM product_variants variants
    WHERE variants.product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids)
      AND (
          EXISTS (SELECT 1 FROM order_items WHERE order_items.variant_id = variants.id)
          OR EXISTS (
              SELECT 1
              FROM product_variants linked
              WHERE linked.master_variant_id = variants.id
                AND linked.product_id NOT IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids)
          )
          OR EXISTS (
              SELECT 1
              FROM product_custom_option_policies policy
              JOIN product_variant_option_values option_value ON option_value.id = policy.product_variant_option_value_id
              WHERE policy.component_variant_id = variants.id
                AND option_value.product_id NOT IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids)
          )
      )

    UNION

    SELECT dependency.required_product_id
    FROM required_products
    JOIN (
        SELECT id AS referencing_product_id, parent_id AS required_product_id
        FROM products
        WHERE parent_id IS NOT NULL
        UNION ALL
        SELECT linked.product_id, master.product_id
        FROM product_variants linked
        JOIN product_variants master ON master.id = linked.master_variant_id
    ) dependency ON dependency.referencing_product_id = required_products.id
    WHERE dependency.required_product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids)
)
SELECT id FROM required_products;

CREATE TEMP TABLE migration_513_brand_wheelset_spoke_route_ids
ON COMMIT DROP
AS
SELECT id
FROM storefront_route_catalog_entries
WHERE route_key LIKE '%brand-wheelset-spoke-specs%'
   OR path ~ '/brand-wheelset-spoke-specs(/|$)'
   OR canonical_path ~ '/brand-wheelset-spoke-specs(/|$)'
   OR (source_type = 'product' AND source_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids))
   OR path ~ '/shop/spoke-repair-kits(/|$)';

CREATE TEMP TABLE migration_513_brand_wheelset_spoke_site_quality_target_ids
ON COMMIT DROP
AS
SELECT id
FROM site_quality_targets
WHERE route_entry_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_route_ids)
   OR canonical_url ~ '/brand-wheelset-spoke-specs([/?#]|$)';

CREATE TEMP TABLE migration_513_brand_wheelset_spoke_site_quality_run_ids
ON COMMIT DROP
AS
SELECT id
FROM site_quality_runs
WHERE target_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_site_quality_target_ids)
   OR target_url ~ '/brand-wheelset-spoke-specs([/?#]|$)';

CREATE TEMP TABLE migration_513_brand_wheelset_spoke_site_quality_finding_ids
ON COMMIT DROP
AS
SELECT id
FROM site_quality_findings
WHERE target_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_site_quality_target_ids)
   OR target_url ~ '/brand-wheelset-spoke-specs([/?#]|$)'
   OR latest_run_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_site_quality_run_ids);

CREATE TEMP TABLE migration_513_brand_wheelset_spoke_faq_ids
ON COMMIT DROP
AS
WITH RECURSIVE page_faqs(id) AS (
    SELECT id
    FROM faqs
    WHERE page_id IN (
        'guides-spokeguides-brand-wheelset-spoke-specs',
        'resources-brand-wheelset-spoke-specs',
        'tools-brand-wheelset-spoke-specs',
        'brand-wheelset-spoke-specs'
    )

    UNION

    SELECT child.id
    FROM faqs child
    JOIN page_faqs parent ON parent.id = child.parent_id
)
SELECT id FROM page_faqs;

CREATE TEMP TABLE migration_513_brand_wheelset_spoke_preflight_run_ids
ON COMMIT DROP
AS
SELECT id
FROM preflight_content_link_runs
WHERE route_entry_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_route_ids)
   OR target_url ~ '/brand-wheelset-spoke-specs([/?#]|$)';

CREATE TEMP TABLE migration_513_brand_wheelset_spoke_preflight_issue_ids
ON COMMIT DROP
AS
SELECT id
FROM preflight_content_link_issues
WHERE route_entry_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_route_ids)
   OR run_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_preflight_run_ids)
   OR target_url ~ '/brand-wheelset-spoke-specs([/?#]|$)'
   OR final_url ~ '/brand-wheelset-spoke-specs([/?#]|$)'
   OR link_url ~ '/brand-wheelset-spoke-specs([/?#]|$)'
   OR source_key LIKE '%brand-wheelset-spoke-specs%';

DELETE FROM cart_items
WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

DELETE FROM quick_buy_session_items
WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

DELETE FROM quick_buy_step_product_specification_templates
WHERE product_specification_template_id IN (
    SELECT id FROM migration_513_spoke_repair_kit_template_ids
);

DELETE FROM quick_buy_step_filters
WHERE spec_definition_id IN (
    SELECT id FROM migration_513_spoke_repair_kit_definition_ids
);

DELETE FROM product_quality_requirement_rules
WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

DELETE FROM review_helpful
WHERE review_id IN (
    SELECT id
    FROM reviews
    WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids)
);

DELETE FROM reviews
WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

DELETE FROM wishlist_items
WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

DELETE FROM product_custom_option_policies
WHERE product_variant_option_value_id IN (
    SELECT id FROM migration_513_spoke_repair_kit_product_option_value_ids
);

DELETE FROM product_variant_option_values
WHERE id IN (SELECT id FROM migration_513_spoke_repair_kit_product_option_value_ids);

-- Remove links between variants being deleted so the immediate self-FK permits the cascade.
UPDATE product_variants
SET master_variant_id = NULL
WHERE master_variant_id IS NOT NULL
  AND product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids)
  AND product_id NOT IN (SELECT id FROM migration_513_repair_kit_products_required_by_existing_references);

-- Break the self-referential catalog parent links before deleting retired products.
UPDATE products
SET parent_id = NULL
WHERE id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

DELETE FROM products
WHERE id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids)
  AND id NOT IN (SELECT id FROM migration_513_repair_kit_products_required_by_existing_references);

UPDATE products
SET product_category_id = NULL,
    product_specification_template_id = NULL,
    featured = FALSE,
    status = 'inactive',
    deleted_at = COALESCE(deleted_at, CURRENT_TIMESTAMP),
    updated_at = CURRENT_TIMESTAMP
WHERE id IN (SELECT id FROM migration_513_repair_kit_products_required_by_existing_references);

UPDATE product_variants
SET is_active = FALSE,
    deleted_at = COALESCE(deleted_at, CURRENT_TIMESTAMP),
    updated_at = CURRENT_TIMESTAMP
WHERE product_id IN (SELECT id FROM migration_513_repair_kit_products_required_by_existing_references);

DELETE FROM quick_buy_step_product_categories
WHERE product_category_id IN (SELECT id FROM migration_513_spoke_repair_kit_category_ids);

UPDATE order_items
SET product_category_id = NULL
WHERE product_category_id IN (SELECT id FROM migration_513_spoke_repair_kit_category_ids);

DELETE FROM faq_pages
WHERE page_id IN (
    'guides-spokeguides-brand-wheelset-spoke-specs',
    'resources-brand-wheelset-spoke-specs',
    'tools-brand-wheelset-spoke-specs',
    'brand-wheelset-spoke-specs'
);

DELETE FROM faqs
WHERE id IN (SELECT id FROM migration_513_brand_wheelset_spoke_faq_ids);

DELETE FROM storefront_url_issue_events
WHERE issue_id IN (
    SELECT id
    FROM storefront_url_issues
    WHERE route_entry_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_route_ids)
);

DELETE FROM storefront_url_issues
WHERE route_entry_id IN (SELECT id FROM migration_513_brand_wheelset_spoke_route_ids);

DELETE FROM preflight_content_link_issues
WHERE id IN (SELECT id FROM migration_513_brand_wheelset_spoke_preflight_issue_ids);

DELETE FROM preflight_content_link_runs
WHERE id IN (SELECT id FROM migration_513_brand_wheelset_spoke_preflight_run_ids);

DELETE FROM site_quality_findings
WHERE id IN (SELECT id FROM migration_513_brand_wheelset_spoke_site_quality_finding_ids);

DELETE FROM site_quality_runs
WHERE id IN (SELECT id FROM migration_513_brand_wheelset_spoke_site_quality_run_ids);

DELETE FROM site_quality_runs_archive
WHERE target_url LIKE '%/tools/brand-wheelset-spoke-specs%'
   OR target_url LIKE '%/guides/spokeguides/brand-wheelset-spoke-specs%'
   OR target_url LIKE '%/resources/brand-wheelset-spoke-specs%'
   OR canonical_url ~ '/brand-wheelset-spoke-specs([/?#]|$)';

DELETE FROM site_quality_targets
WHERE id IN (SELECT id FROM migration_513_brand_wheelset_spoke_site_quality_target_ids);

DELETE FROM storefront_redirect_rules
WHERE source_path ~ '/brand-wheelset-spoke-specs([/?#]|$)'
   OR target_path ~ '/brand-wheelset-spoke-specs([/?#]|$)'
   OR source_path ~ '/shop/spoke-repair-kits([/?#]|$)'
   OR target_path ~ '/shop/spoke-repair-kits([/?#]|$)';

DELETE FROM storefront_route_catalog_entries
WHERE id IN (SELECT id FROM migration_513_brand_wheelset_spoke_route_ids);

-- These staging tables contain copies of FAQ content used by the older down migration.
TRUNCATE TABLE
    faq_complete_wheelset_spoke_specs_503_added_rows,
    faq_complete_wheelset_spoke_specs_503_translations,
    faq_complete_wheelset_spoke_specs_503_page_metadata;

DELETE FROM product_spoke_repair_kit_models
WHERE product_id IN (SELECT id FROM migration_513_spoke_repair_kit_product_ids);

DO $$
DECLARE
    category_to_delete RECORD;
BEGIN
    FOR category_to_delete IN
        SELECT id
        FROM product_categories
        WHERE id IN (SELECT id FROM migration_513_spoke_repair_kit_category_ids)
        ORDER BY depth DESC, id DESC
    LOOP
        DELETE FROM product_categories WHERE id = category_to_delete.id;
    END LOOP;
END $$;

DELETE FROM product_spec_option_items
WHERE spec_definition_id IN (SELECT id FROM migration_513_spoke_repair_kit_definition_ids);

DELETE FROM product_spec_definitions
WHERE id IN (SELECT id FROM migration_513_spoke_repair_kit_definition_ids);

DELETE FROM product_specification_templates
WHERE id IN (SELECT id FROM migration_513_spoke_repair_kit_template_ids);

DROP TABLE IF EXISTS product_spoke_repair_kit_models;
