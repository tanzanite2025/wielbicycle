package checkoutaddress

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"

	"commerce-platform/internal/domain/taxrate"
)

//go:embed geonames-supported-country-postal-code-options.json
var AdministrativePostalCatalog []byte

type checkoutRegionLocalities struct {
	names                         []string
	uniqueTaxLocalityByPostalCode map[string]string
}

var loadCheckoutRegionLocalities = sync.OnceValues(func() (map[string]map[string]*checkoutRegionLocalities, error) {
	var catalog map[string]struct {
		CitiesByState map[string][]struct {
			Code        string
			PostalCodes []string
		}
		CheckoutRegionCodes map[string]string
	}
	if err := json.Unmarshal(AdministrativePostalCatalog, &catalog); err != nil {
		return nil, err
	}
	result := make(map[string]map[string]*checkoutRegionLocalities, len(catalog))
	for country, data := range catalog {
		regions := map[string]map[string]bool{}
		result[country] = map[string]*checkoutRegionLocalities{}
		for source, cities := range data.CitiesByState {
			region := data.CheckoutRegionCodes[source]
			if region == "" {
				region = source
			}
			if regions[region] == nil {
				regions[region] = map[string]bool{}
				result[country][region] = &checkoutRegionLocalities{uniqueTaxLocalityByPostalCode: map[string]string{}}
			}
			for _, city := range cities {
				regions[region][city.Code] = true
				localities := result[country][region].uniqueTaxLocalityByPostalCode
				for _, postal := range city.PostalCodes {
					key := normalizePostalCodeForLocalityLookup(postal)
					if existing, found := localities[key]; found && existing != city.Code {
						localities[key] = ""
					} else {
						localities[key] = city.Code
					}
				}
			}
		}
		for region, cities := range regions {
			names := make([]string, 0, len(cities))
			for city := range cities {
				names = append(names, city)
			}
			sort.Strings(names)
			result[country][region].names = names
		}
	}
	return result, nil
})

func normalizePostalCodeForLocalityLookup(postal string) string {
	return strings.ToUpper(strings.Join(strings.Fields(postal), ""))
}

// A single postal locality can identify an administrative tax district even when the delivery city uses a different name.
func UniqueAdministrativeTaxLocalityForPostalCode(country, region, postal string) (string, error) {
	if postal == "" {
		return "", nil
	}
	catalog, err := loadCheckoutRegionLocalities()
	if err != nil {
		return "", err
	}
	localities := catalog[country][region]
	if localities == nil {
		localities = catalog[country][taxrate.ParentTaxRegionForCheckoutSubdivision(country, region)]
	}
	if localities == nil {
		return "", nil
	}
	for _, equivalent := range EquivalentCheckoutPostalCodeFormats(country, postal) {
		if locality, found := localities.uniqueTaxLocalityByPostalCode[normalizePostalCodeForLocalityLookup(equivalent)]; found {
			return locality, nil
		}
	}
	return "", nil
}

func CheckoutCitySuggestions(country, region, search string) ([]string, error) {
	// Some administrative catalogs (such as US counties) cannot supply a delivery city.
	switch country {
	case "CN", "JP", "TW", "MY", "SE", "RU", "KR":
	default:
		return []string{}, nil
	}
	catalog, err := loadCheckoutRegionLocalities()
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(search))
	result := []string{}
	localities := catalog[country][region]
	if localities == nil {
		return result, nil
	}
	for _, city := range localities.names {
		if strings.HasPrefix(strings.ToLower(city), query) {
			result = append(result, city)
			if len(result) == 30 {
				break
			}
		}
	}
	return result, nil
}
