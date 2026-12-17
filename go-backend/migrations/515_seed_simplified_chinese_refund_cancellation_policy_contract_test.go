package migrations

import (
	"os"
	"strings"
	"testing"
)

func TestSeedSimplifiedChineseRefundCancellationPolicyMigrationContract(t *testing.T) {
	payload, err := os.ReadFile("515_seed_simplified_chinese_refund_cancellation_policy.up.sql")
	if err != nil {
		t.Fatal(err)
	}

	sql := strings.ToLower(string(payload))
	for _, required := range []string{
		"'refund_cancellation_policy'",
		"'zh_cn'",
		"on conflict (key, locale) do nothing",
		"15%–20%",
		"750 美元",
		"5–10 个工作日",
		"100 美元",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("migration is missing %q", required)
		}
	}

	downMigration, err := os.ReadFile("515_seed_simplified_chinese_refund_cancellation_policy.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(string(downMigration)), "value::jsonb =") {
		t.Fatal("down migration must preserve the policy after an administrator edits it")
	}
}
