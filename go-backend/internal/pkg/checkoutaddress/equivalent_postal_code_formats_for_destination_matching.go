package checkoutaddress

import (
	"regexp"
	"strings"
)

// Match only the complete formats accepted by checkout. Keep leading zeroes.
var checkoutPostalCodeFormats = map[string]struct {
	pattern   *regexp.Regexp
	separator string
}{
	"CA": {regexp.MustCompile(`^([A-Z][0-9][A-Z]) ?([0-9][A-Z][0-9])$`), " "},
	"SE": {regexp.MustCompile(`^([0-9]{3}) ?([0-9]{2})$`), " "},
	"CZ": {regexp.MustCompile(`^([0-9]{3}) ?([0-9]{2})$`), " "},
	"GR": {regexp.MustCompile(`^([0-9]{3}) ?([0-9]{2})$`), " "},
	"JP": {regexp.MustCompile(`^([0-9]{3})-?([0-9]{4})$`), "-"},
	"BR": {regexp.MustCompile(`^([0-9]{5})-?([0-9]{3})$`), "-"},
}

func EquivalentCheckoutPostalCodeFormats(country, postalCode string) []string {
	postalCode = strings.ToUpper(strings.TrimSpace(postalCode))
	if format, ok := checkoutPostalCodeFormats[country]; ok {
		if parts := format.pattern.FindStringSubmatch(postalCode); parts != nil {
			return []string{parts[1] + parts[2], parts[1] + format.separator + parts[2]}
		}
	}
	return []string{postalCode}
}

var usZipPlusFour = regexp.MustCompile(`^([0-9]{5})-[0-9]{4}$`)

func FiveDigitUSPostalDistrict(country, postalCode string) string {
	if country == "US" {
		if parts := usZipPlusFour.FindStringSubmatch(postalCode); parts != nil {
			return parts[1]
		}
	}
	return ""
}
