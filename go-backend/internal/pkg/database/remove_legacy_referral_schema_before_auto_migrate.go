package database

import (
	"fmt"

	"gorm.io/gorm"
)

func removeLegacyReferralSchemaBeforeAutoMigrate(db *gorm.DB) error {
	if db == nil || db.Dialector.Name() != "mysql" {
		return nil
	}

	migrator := db.Migrator()
	if migrator.HasTable("settings") {
		if err := db.Exec(
			"DELETE FROM settings WHERE `key` IN (?, ?)",
			"tz_loyalty_referral_referrer_points",
			"tz_loyalty_referral_referee_points",
		).Error; err != nil {
			return fmt.Errorf("delete legacy referral settings: %w", err)
		}
	}
	if migrator.HasTable("outbox_events") {
		if err := db.Exec("DELETE FROM outbox_events WHERE event_type LIKE ?", "referral.%").Error; err != nil {
			return fmt.Errorf("delete pending referral events: %w", err)
		}
	}
	if migrator.HasTable("faqs") {
		if err := db.Exec(
			"UPDATE faqs SET answer = REPLACE(answer, ?, '') WHERE answer LIKE ?",
			"<li><strong>Referrals</strong> - 200 points when a friend makes their first purchase</li>",
			"%<strong>Referrals</strong>%",
		).Error; err != nil {
			return fmt.Errorf("remove retired referral offer from FAQs: %w", err)
		}
	}

	for _, tableName := range []string{
		"referral_transitions",
		"referral_reward_logs",
		"referral_records",
		"user_referral_identities",
		"referral_program_configs",
		"referrals",
	} {
		if migrator.HasTable(tableName) {
			if err := migrator.DropTable(tableName); err != nil {
				return fmt.Errorf("drop referral table %s: %w", tableName, err)
			}
		}
	}

	if migrator.HasTable("coupons") && migrator.HasColumn("coupons", "referral_recipient_user_id") {
		if migrator.HasTable("coupon_usage") {
			if err := db.Exec("DELETE FROM coupon_usage WHERE coupon_id IN (SELECT id FROM coupons WHERE referral_recipient_user_id IS NOT NULL)").Error; err != nil {
				return fmt.Errorf("delete referral-only coupon usage: %w", err)
			}
		}
		if err := db.Exec("DELETE FROM coupons WHERE referral_recipient_user_id IS NOT NULL").Error; err != nil {
			return fmt.Errorf("delete referral-only coupons: %w", err)
		}
		for _, indexName := range []string{
			"idx_coupons_referral_recipient_user",
			"idx_coupons_referral_recipient_user_id",
		} {
			if migrator.HasIndex("coupons", indexName) {
				if err := migrator.DropIndex("coupons", indexName); err != nil {
					return fmt.Errorf("drop coupon index %s: %w", indexName, err)
				}
			}
		}
		if err := migrator.DropColumn("coupons", "referral_recipient_user_id"); err != nil {
			return fmt.Errorf("drop referral coupon recipient column: %w", err)
		}
	}

	if migrator.HasTable("loyalty_program_configs") {
		for _, columnName := range []string{"referral_referrer_points", "referral_referee_points"} {
			if migrator.HasColumn("loyalty_program_configs", columnName) {
				if err := migrator.DropColumn("loyalty_program_configs", columnName); err != nil {
					return fmt.Errorf("drop loyalty column %s: %w", columnName, err)
				}
			}
		}
	}

	return nil
}
