package localbackup

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"
)

func TestConfigurationLoyaltyProgramVersionsPreserveOriginalPolicyFields(t *testing.T) {
	loyalty := `{"id":1,"version":201,"status":"active","enabled":false,"currency":"USD","purchase_earn_points_per_currency_unit":2,"checkin_base_points":5,"checkin_streak_interval_days":7,"checkin_streak_bonus_points":11,"checkin_max_points":29,"created_by":null}`
	for _, example := range []struct {
		name, original, column, replacement string
		valid                               bool
	}{
		{"disabled_original_values", loyalty, "", "", true},
		{"active_version", loyalty, "enabled", "true", true},
		{"invalid_version", loyalty, "version", "0", false},
		{"unknown_status", loyalty, "status", `"draft"`, false},
		{"currency_alias", loyalty, "currency", `"usd"`, false},
		{"unknown_currency", loyalty, "currency", `"ZZZ"`, false},
		{"negative_purchase_points", loyalty, "purchase_earn_points_per_currency_unit", "-1", false},
		{"zero_checkin_interval", loyalty, "checkin_streak_interval_days", "0", false},
		{"checkin_maximum_below_base", loyalty, "checkin_max_points", "4", false},
		{"invalid_creator", loyalty, "created_by", "0", false},
		{"missing_enabled_state", loyalty, "enabled", "null", false},
	} {
		t.Run(example.name, func(t *testing.T) {
			row := json.RawMessage(example.original)
			if example.column != "" {
				var object map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(row, &object))
				object[example.column] = json.RawMessage(example.replacement)
				var err error
				row, err = json.Marshal(object)
				require.NoError(t, err)
			}
			original := string(row)
			err := validateConfigurationModuleMissingLoyaltyProgramVersionDomainRows(map[string][]json.RawMessage{"loyalty_program_configs": {row}})
			require.Equal(t, example.valid, err == nil, "%v", err)
			require.Equal(t, original, string(row))
		})
	}
	for _, table := range strings.Fields("user_loyalty loyalty_transactions check_ins coupon_usage outbox_events") {
		require.False(t, configurationModuleHasMissingSiteContentWriteContract(selectedBusinessModuleCompleteSnapshot{Modules: []string{"configuration"}}, table), table)
	}
}

func configurationLoyaltyProgramVersionRestoreIntegrationScenarios() []string {
	return []string{
		"program_partial_archived_loyalty_restore",
		"program_invalid_loyalty_currency", "program_invalid_loyalty_status", "program_invalid_loyalty_checkin_interval",
		"program_invalid_loyalty_checkin_maximum", "program_invalid_loyalty_version",
		"program_loyalty_active_policy_conflict", "program_loyalty_restored_active_not_latest",
		"program_changed_existing_loyalty", "program_changed_original_creator", "program_missing_original_creator",
		"program_partial_loyalty_invalid_current_active", "legacy_v8_policy_requires_rehearsal",
	}
}

func createConfigurationLoyaltyProgramVersionRestoreFixture(t *testing.T, database *sql.DB, scenario string) {
	t.Helper()
	_, err := database.ExecContext(context.Background(), `
UPDATE loyalty_program_configs SET status='archived' WHERE status='active';
INSERT INTO users(id,email,username,password,role) VALUES(900172,'original-policy-creator@example.invalid','original-policy-creator','synthetic-password','admin');
INSERT INTO loyalty_program_configs(id,version,status,enabled,currency,exchange_rate_points,purchase_earn_points_per_currency_unit,checkin_base_points,checkin_streak_interval_days,checkin_streak_bonus_points,checkin_max_points,created_by,created_at,updated_at)
VALUES(900170,200,'archived',false,'USD',100,2,5,7,11,29,900172,'2025-01-02 03:04:05','2025-01-02 03:04:05'),
(900171,201,'active',true,'USD',100,3,7,9,13,41,900172,'2025-01-03 03:04:05','2025-01-03 03:04:05');
`)
	require.NoError(t, err)
	mutation := map[string]string{
		"program_invalid_loyalty_currency":               `UPDATE loyalty_program_configs SET currency='ZZZ' WHERE id=900170`,
		"program_invalid_loyalty_status":                 `UPDATE loyalty_program_configs SET status='pending' WHERE id=900170`,
		"program_invalid_loyalty_checkin_interval":       `UPDATE loyalty_program_configs SET checkin_streak_interval_days=0 WHERE id=900170`,
		"program_invalid_loyalty_checkin_maximum":        `UPDATE loyalty_program_configs SET checkin_max_points=4 WHERE id=900170`,
		"program_invalid_loyalty_version":                `UPDATE loyalty_program_configs SET version=0 WHERE id=900170`,
		"program_partial_loyalty_invalid_current_active": `UPDATE loyalty_program_configs SET checkin_streak_interval_days=0 WHERE id=900171`,
	}[scenario]
	if mutation != "" {
		_, err = database.ExecContext(context.Background(), mutation)
		require.NoError(t, err)
	}
}

func deleteConfigurationLoyaltyProgramVersionFixtureAndPreserveTargetOnlyHistory(t *testing.T, database *sql.DB, scenario string) int {
	t.Helper()
	statement, count := `DELETE FROM loyalty_program_configs WHERE id IN(900170,900171);`, 2
	switch scenario {
	case "program_partial_archived_loyalty_restore", "program_partial_loyalty_invalid_current_active":
		statement, count = `DELETE FROM loyalty_program_configs WHERE id=900170;`, 1
	case "program_changed_existing_loyalty":
		statement, count = ``, 0
	}
	if statement != "" {
		_, err := database.ExecContext(context.Background(), statement)
		require.NoError(t, err)
	}
	_, err := database.ExecContext(context.Background(), `
INSERT INTO loyalty_program_configs(id,version,status,enabled,currency,exchange_rate_points,purchase_earn_points_per_currency_unit,checkin_base_points,checkin_streak_interval_days,checkin_streak_bonus_points,checkin_max_points)
VALUES(900179,199,'archived',false,'USD',100,0,1,7,0,1);
`)
	require.NoError(t, err)
	mutation := map[string]string{
		"program_loyalty_active_policy_conflict":     `UPDATE loyalty_program_configs SET status='active',version=202 WHERE id=900179`,
		"program_loyalty_restored_active_not_latest": `UPDATE loyalty_program_configs SET version=202 WHERE id=900179`,
		"program_changed_existing_loyalty":           `UPDATE loyalty_program_configs SET enabled=NOT enabled WHERE id=900170`,
		"program_changed_original_creator":           `UPDATE users SET username='changed-policy-creator' WHERE id=900172`,
		"program_missing_original_creator":           `DELETE FROM users WHERE id=900172`,
	}[scenario]
	if mutation != "" {
		_, err = database.ExecContext(context.Background(), mutation)
		require.NoError(t, err)
	}
	return count
}

func loyaltyProgramVersionIntegrationScenarioRequiresRejection(scenario string) bool {
	return strings.HasPrefix(scenario, "program_") && !strings.HasSuffix(scenario, "_restore")
}

func verifyRestoredLoyaltyProgramVersionsThroughReadOnlyBusinessServices(t *testing.T, database *sql.DB) {
	t.Helper()
	tx, err := database.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	require.NoError(t, err)
	defer tx.Rollback()
	gormDatabase, err := gorm.Open(postgres.New(postgres.Config{Conn: tx}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	loyaltyProgram := service.NewLoyaltyProgramService(repository.NewLoyaltyProgramRepository(gormDatabase))
	active, err := loyaltyProgram.GetPublicConfig()
	require.NoError(t, err)
	require.EqualValues(t, 900171, active.ID)
	require.Equal(t, 201, active.Version)
	require.True(t, active.Enabled)
	require.Equal(t, 3, active.PurchaseEarnPointsPerUnit)
	require.Equal(t, 9, active.CheckInStreakIntervalDays)
	var historicalStatus, historicalCreatedAt string
	var historicalEnabled bool
	require.NoError(t, tx.QueryRowContext(context.Background(), `SELECT status,enabled,to_char(created_at,'YYYY-MM-DD HH24:MI:SS') FROM loyalty_program_configs WHERE id=900170`).Scan(&historicalStatus, &historicalEnabled, &historicalCreatedAt))
	require.Equal(t, "archived", historicalStatus)
	require.False(t, historicalEnabled)
	require.Equal(t, "2025-01-02 03:04:05", historicalCreatedAt)
	var targetOnlyHistory int
	require.NoError(t, tx.QueryRowContext(context.Background(), `SELECT count(*) FROM loyalty_program_configs WHERE id=900179 AND version=199 AND status='archived'`).Scan(&targetOnlyHistory))
	require.Equal(t, 1, targetOnlyHistory)
}
