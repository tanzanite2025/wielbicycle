package migrations

import (
	"os"
	"strings"
	"testing"
)

func TestLegacyProviderWaybillMigrationStoresSuccessfulCreateSnapshotsAndIdempotencyKey(t *testing.T) {
	contents, err := os.ReadFile("383_create_shipping_legacyprovider_waybills.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(string(contents))
	for _, required := range []string{
		"create table if not exists shipping_legacyprovider_waybills",
		"request_data jsonb not null",
		"response_data jsonb not null",
		"unique (order_id, product_code)",
		"unique (waybill_number)",
	} {
		if !strings.Contains(lower, required) {
			t.Fatalf("LegacyProvider waybill migration is missing %q", required)
		}
	}
}

func TestLegacyProviderWaybillMigrationCanBeRolledBack(t *testing.T) {
	contents, err := os.ReadFile("383_create_shipping_legacyprovider_waybills.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(string(contents)), "drop table if exists shipping_legacyprovider_waybills") {
		t.Fatal("LegacyProvider waybill migration rollback is missing table drop")
	}
}
