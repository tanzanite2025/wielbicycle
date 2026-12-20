package localbackup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/shipping"
)

func configurationModuleMissingCustomerShippingTemplatesRulesWritableTableNames() []string {
	return []string{"shipping_templates", "shipping_rules"}
}

func validateConfigurationModuleMissingCustomerShippingTemplatesRulesDomainRows(missing map[string][]json.RawMessage) error {
	for _, table := range configurationModuleMissingCustomerShippingTemplatesRulesWritableTableNames() {
		for _, row := range missing[table] {
			if err := validateConfigurationModuleRestoredCustomerShippingTemplateOrRuleRow(table, row); err != nil {
				return fmt.Errorf("运费模板或计费规则字段无效（%s）：%w", table, err)
			}
		}
	}
	return nil
}

func validateConfigurationModuleRestoredCustomerShippingTemplateOrRuleRow(table string, row json.RawMessage) error {
	var object map[string]json.RawMessage
	if json.Unmarshal(row, &object) != nil || object == nil {
		return errors.New("expected complete shipping configuration object")
	}
	field := func(column string) string {
		value, _ := readBusinessModuleSnapshotRowColumnText(row, column)
		return value
	}
	positiveID := func(column string, optional bool) bool {
		if optional && string(object[column]) == "null" {
			return true
		}
		value, err := strconv.ParseInt(field(column), 10, 64)
		return err == nil && value > 0
	}
	nonnegativeIntegers := func(columns string) bool {
		for _, column := range strings.Fields(columns) {
			value, err := strconv.ParseInt(field(column), 10, 64)
			if err != nil || value < 0 {
				return false
			}
		}
		return true
	}
	if !positiveID("id", false) {
		return errors.New("invalid shipping configuration identity")
	}
	if table == "shipping_rules" {
		if !positiveID("template_id", false) || !currency.IsCatalogCode(field("currency")) || field("currency") != currency.NormalizeCode(field("currency")) || !nonnegativeIntegers("min_value_minor max_value_minor fee_minor additional_minor") {
			return errors.New("invalid rule template, currency or exact monetary amount")
		}
		// Read dimension thresholds directly: ShippingRule's JSON contract
		// intentionally omits these columns. Do not round through float64.
		for _, column := range []string{"min_value", "max_value"} {
			value, ok := new(big.Rat).SetString(field(column))
			if !configurationModuleRestoredPositiveDecimalPattern.MatchString(field(column)) || !ok || value.Sign() < 0 || !new(big.Rat).Mul(value, big.NewRat(1000, 1)).IsInt() {
				return errors.New("invalid exact rule dimensional threshold")
			}
		}
		minimum, _ := new(big.Rat).SetString(field("min_value"))
		maximum, _ := new(big.Rat).SetString(field("max_value"))
		minimumMinor, _ := strconv.ParseInt(field("min_value_minor"), 10, 64)
		maximumMinor, _ := strconv.ParseInt(field("max_value_minor"), 10, 64)
		if (maximum.Sign() > 0 && maximum.Cmp(minimum) < 0) || (maximumMinor > 0 && maximumMinor < minimumMinor) {
			return errors.New("rule maximum cannot precede minimum")
		}
		return nil
	}
	if strings.TrimSpace(field("name")) == "" {
		return errors.New("shipping configuration name is required")
	}
	if !currency.IsCatalogCode(field("currency")) || field("currency") != currency.NormalizeCode(field("currency")) || !nonnegativeIntegers("free_threshold_minor default_fee_minor customer_first_weight_grams customer_additional_weight_grams customer_min_charge_weight_grams customer_volumetric_divisor customer_remote_surcharge_minor customer_eta_min_days customer_eta_max_days") {
		return errors.New("invalid template currency or billing amounts")
	}
	switch field("type") {
	case "weight", "quantity", "price", "amount", shipping.ShippingTemplateTypeSystemFreeShipping:
	default:
		return errors.New("unsupported customer shipping template type")
	}
	if field("template_kind") != shipping.ShippingTemplateKindCarrier && field("template_kind") != shipping.ShippingTemplateKindSystemFreeShipping {
		return errors.New("invalid template kind")
	}
	if field("customer_billing_mode") == "" || field("customer_volumetric_divisor") == "0" || !configurationModuleRestoredPositiveDecimalPattern.MatchString(field("customer_fuel_surcharge_percent_decimal")) {
		return errors.New("billing defaults must already be explicit in the original row")
	}
	if err := validateConfigurationModuleRestoredShippingStringArray(field("customer_remote_postal_codes"), false); err != nil {
		return err
	}
	if err := validateConfigurationModuleRestoredCustomerShippingCountryScope(field("free_shipping_countries")); err != nil {
		return err
	}
	if err := validateConfigurationModuleRestoredCustomerShippingCountryScope(field("country_codes")); err != nil {
		return err
	}
	// PostgreSQL represents NUMERIC as a JSON number whereas the domain API
	// uses a decimal string. Convert only the validation copy, never the row.
	object["customer_fuel_surcharge_percent_decimal"], _ = json.Marshal(field("customer_fuel_surcharge_percent_decimal"))
	encoded, err := json.Marshal(object)
	if err != nil {
		return err
	}
	var template shipping.ShippingTemplate
	if err := json.Unmarshal(encoded, &template); err != nil {
		return err
	}
	isSystem := template.TemplateKind == shipping.ShippingTemplateKindSystemFreeShipping
	if isSystem != (template.Type == shipping.ShippingTemplateTypeSystemFreeShipping) || (isSystem && (!template.IsSystemManaged || !template.FreeShipping || template.FreeThresholdMinor != 0 || template.DefaultFeeMinor != 0)) {
		return errors.New("inconsistent system free-shipping identity or customer pricing")
	}
	if !isSystem && len(template.ShippingCountryCodes()) == 0 {
		return errors.New("customer shipping template requires at least one country")
	}
	return template.ValidateCustomerShippingBillingConfiguration()
}

func validateConfigurationModuleRestoredCustomerShippingCountryScope(value string) error {
	if err := validateConfigurationModuleRestoredShippingStringArray(value, false); err != nil {
		return err
	}
	var codes []string
	_ = json.Unmarshal([]byte(value), &codes)
	for _, code := range codes {
		if code != "*" && code != "ALL" && code != "GLOBAL" && code != "WORLDWIDE" && !configurationModuleRestoredCountryCodePattern.MatchString(code) {
			return errors.New("invalid shipping country scope")
		}
	}
	return nil
}

// validateConfigurationModuleRestoredCustomerShippingBillingRelationships
// keeps the customer template and rule contract independent from carrier data.
func validateConfigurationModuleRestoredCustomerShippingBillingRelationships(ctx context.Context, tx *sql.Tx, missing map[string][]json.RawMessage) error {
	for _, table := range []string{"shipping_templates", "shipping_rules"} {
		for _, row := range missing[table] {
			if err := validateConfigurationModuleRestoredCustomerShippingTemplateOrRuleRow(table, row); err != nil {
				return err
			}
		}
	}
	return nil
}
