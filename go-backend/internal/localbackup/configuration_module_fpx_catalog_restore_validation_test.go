package localbackup

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfigurationFpxCatalogRestoreRejectsInvalidChannelAndCarrierServiceRows(t *testing.T) {
	carrierService := `{"id":1,"carrier_id":2,"fpx_channel_id":null,"service_code":"ORIGINAL","service_name":"Original service","countries":"[\"US\"]","currency":"EUR","billing_mode":"actual_weight","first_weight_grams":1000,"additional_weight_grams":500,"min_charge_weight_grams":0,"volumetric_divisor":6000,"remote_surcharge_minor":9007199254740993,"remote_postal_codes":"[\"100*\"]","eta_min_days":2,"eta_max_days":5,"fuel_surcharge_percent_decimal":7.123456789012345}`
	fpxChannel := `{"id":1,"environment":"production","service_code":"ORIGINAL","display_name":"Original channel","countries":"[\"US\"]"}`
	for _, sample := range []struct {
		name, table, row, column, replacement string
		valid                                 bool
	}{
		{"valid_provider_service", "shipping_carrier_services", carrierService, "", "", true},
		{"negative_provider_fee", "shipping_carrier_services", carrierService, "remote_surcharge_minor", "-1", false},
		{"invalid_provider_currency", "shipping_carrier_services", carrierService, "currency", `"ZZZ"`, false},
		{"production_fpx_channel", "shipping_fpx_channels", fpxChannel, "", "", true},
		{"test_fpx_channel", "shipping_fpx_channels", fpxChannel, "environment", `"test"`, true},
		{"invalid_fpx_environment", "shipping_fpx_channels", fpxChannel, "environment", `"fat"`, false},
		{"fpx_code_requires_normalization", "shipping_fpx_channels", fpxChannel, "service_code", `" ORIGINAL "`, false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			row := json.RawMessage(sample.row)
			if sample.column != "" {
				var object map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(row, &object))
				object[sample.column] = json.RawMessage(sample.replacement)
				var err error
				row, err = json.Marshal(object)
				require.NoError(t, err)
			}
			before := string(row)
			err := validateConfigurationModuleMissingShippingCarrierServicesAndPublishedChannelsDomainRows(map[string][]json.RawMessage{sample.table: {row}})
			require.Equal(t, sample.valid, err == nil, "%v", err)
			require.Equal(t, before, string(row))
		})
	}
}
