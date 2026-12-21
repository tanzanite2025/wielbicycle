"""Generate admin display labels from Unicode CLDR common/subdivisions/zh.xml."""
import json
import sys
from pathlib import Path
from xml.etree import ElementTree

admin_directory = Path(__file__).resolve().parents[1]
# Source: https://github.com/unicode-org/cldr/blob/release-47/common/subdivisions/zh.xml
subdivision_labels = {
    entry.attrib["type"]: entry.text
    for entry in ElementTree.parse(sys.argv[1]).iter("subdivision")
    if entry.text and "alt" not in entry.attrib
}
catalog = json.loads((admin_directory / "node_modules/country-region-data/data.json").read_text(encoding="utf-8"))
iso_labels = {}
for country in catalog:
    country_code = country["countryShortCode"]
    names = {}
    for region in country["regions"]:
        code = region.get("shortCode")
        label = subdivision_labels.get((country_code + str(code)).lower())
        if code and label:
            names[code.upper()] = label
    if names:
        iso_labels[country_code] = names

# Postal data and ISO sometimes assign the same code to different places.
# Map those postal identifiers independently before looking up a CLDR label.
postal_to_checkout = json.loads((admin_directory / "src/data/checkoutRegionCodesByGeoNamesPostalRegion.json").read_text(encoding="utf-8"))
russian_iso_codes_by_checkout_code = {"KLN": "KGD", "MU": "MUR", "NOA": "SE", "TU": "TY"}
for checkout_code, iso_code in russian_iso_codes_by_checkout_code.items():
    label = subdivision_labels.get(("ru" + iso_code).lower())
    if label:
        iso_labels["RU"][checkout_code] = label
custom_labels = {"RU": {"08":"拜科努尔"}, "CN":{"HK":"香港特别行政区","MO":"澳门特别行政区"}, "TW":{"HSQ":"新竹","CYQ":"嘉义"}}
postal_catalog = json.loads((admin_directory / "../../internal/pkg/checkoutaddress/geonames-supported-country-postal-code-options.json").read_text(encoding="utf-8"))
postal_labels = {}
for country, data in postal_catalog.items():
    names = {}
    for code, region in data["regions"].items():
        iso_code = postal_to_checkout.get(country, {}).get(code, code)
        if country == "RU":
            iso_code = russian_iso_codes_by_checkout_code.get(iso_code, iso_code)
        label = custom_labels.get(country, {}).get(code) or subdivision_labels.get((country + iso_code).lower())
        if label:
            names[region["name"]] = label
    postal_labels[country] = names
iso_labels["CN"].update(custom_labels["CN"])

output = "// Subdivision labels from Unicode CLDR 47 (Unicode-3.0), https://www.unicode.org/license.txt\n"
for variable, labels in [("chineseCountryRegionNames", iso_labels), ("chinesePostalRegionNamesBySourceName", postal_labels)]:
    output += f"export const {variable}: Record<string, Record<string, string>> = "
    output += json.dumps(labels, ensure_ascii=False, sort_keys=True, indent=2) + "\n"
(admin_directory / "src/data/chineseCountryRegionNames.ts").write_text(output, encoding="utf-8")
