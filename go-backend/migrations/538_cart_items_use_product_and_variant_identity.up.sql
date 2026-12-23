DROP INDEX IF EXISTS uq_cart_items_identity;

DELETE FROM cart_items
 WHERE variant_id IS NULL OR variant_id = 0;

WITH duplicate_cart_groups AS (
    SELECT cart_id,
           product_id,
           variant_id,
           MIN(id) AS canonical_id,
           SUM(quantity) AS total_quantity
      FROM cart_items
     GROUP BY cart_id, product_id, variant_id
    HAVING COUNT(*) > 1
), latest_cart_prices AS (
    SELECT DISTINCT ON (cart_id, product_id, variant_id)
           cart_id,
           product_id,
           variant_id,
           price_minor,
           currency
      FROM cart_items
     ORDER BY cart_id,
              product_id,
              variant_id,
              updated_at DESC NULLS LAST,
              id DESC
)
UPDATE cart_items AS target
   SET quantity = canonical.total_quantity,
       price_minor = latest.price_minor,
       currency = latest.currency,
       updated_at = CURRENT_TIMESTAMP
  FROM duplicate_cart_groups AS canonical
  JOIN latest_cart_prices AS latest
    ON latest.cart_id = canonical.cart_id
   AND latest.product_id = canonical.product_id
   AND latest.variant_id = canonical.variant_id
 WHERE target.id = canonical.canonical_id;

WITH duplicate_cart_groups AS (
    SELECT cart_id,
           product_id,
           variant_id,
           MIN(id) AS canonical_id
      FROM cart_items
     GROUP BY cart_id, product_id, variant_id
    HAVING COUNT(*) > 1
)
DELETE FROM cart_items AS duplicate
 USING duplicate_cart_groups AS grouped
 WHERE duplicate.cart_id = grouped.cart_id
   AND duplicate.product_id = grouped.product_id
   AND duplicate.variant_id = grouped.variant_id
   AND duplicate.id <> grouped.canonical_id;

ALTER TABLE cart_items
    ALTER COLUMN variant_id SET NOT NULL;

ALTER TABLE cart_items
    DROP COLUMN IF EXISTS configuration_hash,
    DROP COLUMN IF EXISTS configuration;

CREATE UNIQUE INDEX uq_cart_items_identity
    ON cart_items(cart_id, product_id, variant_id);
