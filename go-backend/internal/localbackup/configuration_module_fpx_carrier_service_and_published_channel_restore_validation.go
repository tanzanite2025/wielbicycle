package localbackup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/lib/pq"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/shipping"
)

// 4PX channels are restored before carrier services and route memberships.
// Credentials, sync commands and tracking controls remain outside this scope.
func configurationModuleMissingShippingCarrierServicesAndPublishedChannelsWritableTableNames() []string {
	return []string{"shipping_fpx_channels", "shipping_carrier_services"}
}

func validateConfigurationModuleMissingShippingCarrierServicesAndPublishedChannelsDomainRows(missing map[string][]json.RawMessage) error {
	for _, table := range configurationModuleMissingShippingCarrierServicesAndPublishedChannelsWritableTableNames() {
		for _, row := range missing[table] {
			if err := validateConfigurationModuleRestoredShippingCarrierServiceOrFpxChannelCompleteRow(table, row); err != nil {
				return fmt.Errorf("承运服务或4PX发布渠道字段无效（%s）：%w", table, err)
			}
		}
	}
	return nil
}

func validateConfigurationModuleRestoredShippingCarrierServiceOrFpxChannelCompleteRow(table string, row json.RawMessage) error {
	var object map[string]json.RawMessage
	if json.Unmarshal(row, &object) != nil || object == nil {
		return errors.New("expected complete shipping reference object")
	}
	field := func(column string) string {
		value, _ := readBusinessModuleSnapshotRowColumnText(row, column)
		return value
	}
	positiveID := func(column string, optional bool) bool {
		if optional && (string(object[column]) == "null" || field(column) == "") {
			return true
		}
		id, err := strconv.ParseInt(field(column), 10, 64)
		return err == nil && id > 0
	}
	if !positiveID("id", false) {
		return errors.New("invalid shipping reference identity")
	}
	if table == "shipping_carrier_services" {
		if err := validateConfigurationModuleRestoredCustomerShippingCountryScope(field("countries")); err != nil {
			return err
		}
		if !positiveID("carrier_id", false) || !positiveID("fpx_channel_id", true) || strings.TrimSpace(field("service_code")) == "" || strings.TrimSpace(field("service_name")) == "" || !currency.IsCatalogCode(field("currency")) || field("currency") != currency.NormalizeCode(field("currency")) {
			return errors.New("invalid carrier, supported collection identity, service name or provider currency")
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
	if table != "shipping_fpx_channels" {
		return errors.New("unregistered shipping reference table")
	}
	if err := validateConfigurationModuleRestoredCustomerShippingCountryScope(field("countries")); err != nil {
		return err
	}
	environment := field("environment")
	if environment != "production" && environment != "test" {
		return errors.New("original 4PX environment must be explicit and canonical")
	}
	if strings.TrimSpace(field("service_code")) == "" || field("service_code") != strings.TrimSpace(field("service_code")) || strings.TrimSpace(field("display_name")) == "" || field("display_name") != strings.TrimSpace(field("display_name")) {
		return errors.New("original 4PX channel identity cannot be empty or normalized during recovery")
	}
	var channel shipping.FpxChannel
	if err := json.Unmarshal(row, &channel); err != nil {
		return err
	}
	return channel.Validate()
}

// Expand by stable channel and service IDs so a partial channel restore also
// validates retained services and route memberships affected by that channel.
func validateConfigurationModuleRestoredShippingServicesAndFpxPublishedChannels(ctx context.Context, tx *sql.Tx, missing map[string][]json.RawMessage) error {
	serviceIDs, fpxIDs := []string{}, []string{}
	for _, table := range configurationModuleMissingShippingCarrierServicesAndPublishedChannelsWritableTableNames() {
		for _, row := range missing[table] {
			id, _ := readBusinessModuleSnapshotRowColumnText(row, "id")
			if table == "shipping_carrier_services" {
				serviceIDs = append(serviceIDs, id)
			} else {
				fpxIDs = append(fpxIDs, id)
			}
		}
	}
	if len(serviceIDs)+len(fpxIDs) == 0 {
		return nil
	}
	services, err := readProductCatalogRows(ctx, tx, "shipping_carrier_services", `r.id::text=ANY($1) OR r.fpx_channel_id::text=ANY($2)`, pq.Array(serviceIDs), pq.Array(fpxIDs))
	if err != nil {
		return err
	}
	for _, row := range services {
		id, _ := readBusinessModuleSnapshotRowColumnText(row, "id")
		serviceIDs = append(serviceIDs, id)
		channelID, _ := readBusinessModuleSnapshotRowColumnText(row, "fpx_channel_id")
		if channelID != "" {
			fpxIDs = append(fpxIDs, channelID)
		}
		if err := validateConfigurationModuleRestoredShippingCarrierServiceOrFpxChannelCompleteRow("shipping_carrier_services", row); err != nil {
			return fmt.Errorf("受影响的现有承运服务无效：%w", err)
		}
	}
	channels, err := readProductCatalogRows(ctx, tx, "shipping_fpx_channels", `r.id::text=ANY($1)`, pq.Array(fpxIDs))
	if err != nil {
		return err
	}
	for _, row := range channels {
		if err := validateConfigurationModuleRestoredShippingCarrierServiceOrFpxChannelCompleteRow("shipping_fpx_channels", row); err != nil {
			return fmt.Errorf("受影响的现有4PX发布渠道字段无效：%w", err)
		}
	}
	var invalid bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS (
 SELECT 1 FROM public.shipping_carrier_services s LEFT JOIN public.carriers c ON c.id=s.carrier_id
 LEFT JOIN public.shipping_fpx_channels f ON f.id=s.fpx_channel_id
 WHERE s.id::text=ANY($1) AND s.deleted_at IS NULL AND (c.id IS NULL OR c.deleted_at IS NOT NULL OR
 (UPPER(TRIM(c.code)) IN ('4PX','FPX') AND (f.id IS NULL OR f.deleted_at IS NOT NULL OR f.environment<>'production' OR NOT f.enabled)) OR
 (UPPER(TRIM(c.code)) NOT IN ('4PX','FPX') AND s.fpx_channel_id IS NOT NULL)))`, pq.Array(serviceIDs)).Scan(&invalid)
	if err != nil {
		return err
	}
	if invalid {
		return errors.New("承运服务和4PX生产发布渠道不兼容；恢复不会自动改绑或联网同步")
	}
	groups, err := readProductCatalogRows(ctx, tx, "shipping_route_groups", `EXISTS (SELECT 1 FROM public.shipping_route_group_carrier_services m WHERE m.route_group_id=r.id AND m.carrier_service_id::text=ANY($1))`, pq.Array(serviceIDs))
	if err != nil {
		return err
	}
	if len(groups) > 0 {
		return validateConfigurationModuleRestoredCustomerShippingBillingAndPublishedRouteRelationships(ctx, tx, map[string][]json.RawMessage{"shipping_route_groups": groups})
	}
	return nil
}
