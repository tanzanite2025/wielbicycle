package localbackup

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/shipping"
)

func validateConfigurationModuleMissingShippingCarrierServiceDomainRows(missing map[string][]json.RawMessage) error {
	for _, row := range missing["shipping_carrier_services"] {
		if err := validateConfigurationModuleRestoredShippingCarrierServiceRow(row); err != nil {
			return err
		}
	}
	return nil
}

func validateConfigurationModuleRestoredShippingCarrierServiceRow(row json.RawMessage) error {
	var object map[string]json.RawMessage
	if json.Unmarshal(row, &object) != nil || object == nil {
		return errors.New("expected complete carrier service object")
	}
	field := func(column string) string {
		value, _ := readBusinessModuleSnapshotRowColumnText(row, column)
		return value
	}
	positiveID := func(column string) bool {
		id, err := strconv.ParseInt(field(column), 10, 64)
		return err == nil && id > 0
	}
	if !positiveID("id") || !positiveID("carrier_id") || strings.TrimSpace(field("service_code")) == "" || strings.TrimSpace(field("service_name")) == "" || !currency.IsCatalogCode(field("currency")) || field("currency") != currency.NormalizeCode(field("currency")) {
		return errors.New("invalid carrier identity, service name or provider currency")
	}
	if err := validateConfigurationModuleRestoredCustomerShippingCountryScope(field("countries")); err != nil {
		return err
	}
	switch field("billing_mode") {
	case "actual_weight", "volumetric_weight", "greater_of_actual_and_volumetric":
	default:
		return errors.New("invalid provider billing mode")
	}
	values := map[string]int64{}
	for _, column := range strings.Fields("first_weight_grams additional_weight_grams min_charge_weight_grams volumetric_divisor remote_surcharge_minor eta_min_days eta_max_days") {
		value, err := strconv.ParseInt(field(column), 10, 64)
		if err != nil || value < 0 {
			return errors.New("invalid exact provider billing amount or weight")
		}
		values[column] = value
	}
	if values["volumetric_divisor"] == 0 || (values["eta_min_days"] > 0 && values["eta_max_days"] > 0 && values["eta_max_days"] < values["eta_min_days"]) {
		return errors.New("invalid provider divisor or delivery time range")
	}
	if err := validateConfigurationModuleRestoredShippingStringArray(field("remote_postal_codes"), false); err != nil {
		return err
	}
	if !configurationModuleRestoredPositiveDecimalPattern.MatchString(field("fuel_surcharge_percent_decimal")) {
		return errors.New("provider fuel surcharge must be an original exact decimal")
	}
	_, err := (shipping.CarrierService{FuelSurchargePercentDecimal: field("fuel_surcharge_percent_decimal")}).FuelSurchargeRate()
	return err
}
