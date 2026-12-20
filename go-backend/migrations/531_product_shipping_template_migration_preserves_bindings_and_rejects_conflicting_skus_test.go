package migrations_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProductShippingTemplateMigrationPreservesBindingsAndRejectsConflictingSKUs(t *testing.T) {
	up := readMigrationFile(t, "531_bind_one_shipping_template_to_each_product.up.sql")
	down := readMigrationFile(t, "531_bind_one_shipping_template_to_each_product.down.sql")
	tx := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	executeMigrationStatement := func(statement string) {
		t.Helper()
		_, err := tx.ExecContext(t.Context(), statement)
		require.NoError(t, err)
	}
	executeMigrationStatement(`
		ALTER TABLE product_variants ADD COLUMN product_id bigint, ADD COLUMN deleted_at timestamptz;
		CREATE TEMP TABLE shipping_templates (id bigint PRIMARY KEY);
		CREATE TEMP TABLE product_shipping_template_bindings
			(id bigserial PRIMARY KEY, product_id bigint, variant_id bigint, shipping_template_id bigint, enabled boolean DEFAULT true, deleted_at timestamptz);
		INSERT INTO shipping_templates VALUES (10), (20);
		INSERT INTO products(id) VALUES (2), (3), (4);
		INSERT INTO product_variants(id, product_id) VALUES (11,1),(12,1),(21,2),(22,2),(31,3),(41,4);
		INSERT INTO product_shipping_template_bindings(product_id,variant_id,shipping_template_id)
			VALUES (1,11,10), (2,21,10), (2,22,20), (3,31,10), (3,31,20);
		SAVEPOINT before_shipping_template_migration;
	`)
	// Partially bound, conflicting across SKUs, and multiple templates on one SKU.
	_, err := tx.ExecContext(t.Context(), up)
	require.ErrorContains(t, err, "Resolve inconsistent SKU shipping templates before migrating products: 1, 2, 3")
	executeMigrationStatement("ROLLBACK TO SAVEPOINT before_shipping_template_migration")
	var count int
	require.NoError(t, tx.QueryRowContext(t.Context(), "SELECT count(*) FROM product_shipping_template_bindings").Scan(&count))
	require.Equal(t, 5, count)
	executeMigrationStatement(`
		INSERT INTO product_shipping_template_bindings(product_id,variant_id,shipping_template_id) VALUES (1,12,10);
		UPDATE product_variants SET deleted_at = now() WHERE id = 22;
		UPDATE product_shipping_template_bindings SET enabled = false WHERE product_id = 3 AND shipping_template_id = 20;
		INSERT INTO product_shipping_template_bindings(product_id,variant_id,shipping_template_id,deleted_at) VALUES (1,11,20,now());
	`)
	executeMigrationStatement(up)
	var bindings string
	require.NoError(t, tx.QueryRowContext(t.Context(), `
		SELECT string_agg(id || '=' || coalesce(shipping_template_id::text, 'NULL'), ',' ORDER BY id) FROM products
	`).Scan(&bindings))
	require.Equal(t, "1=10,2=10,3=10,4=NULL", bindings)

	executeMigrationStatement(down)
	require.NoError(t, tx.QueryRowContext(t.Context(), `
		SELECT string_agg(variant_id || '=' || shipping_template_id, ',' ORDER BY variant_id) FROM product_shipping_template_bindings
	`).Scan(&bindings))
	require.Equal(t, "11=10,12=10,21=10,31=10", bindings)
}
