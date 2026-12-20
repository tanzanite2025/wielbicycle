import checkoutRegionCodesByGeoNamesPostalRegion from './checkoutRegionCodesByGeoNamesPostalRegion.json'

const postalRegionMappings: Record<string, Record<string, string>> = checkoutRegionCodesByGeoNamesPostalRegion
export function getPostalCitiesForCheckoutRegion(
  countryCode: string,
  checkoutRegionCode: string,
  regions: Record<string, Array<{ code: string; postalCodes: string[] }>>,
) {
  const mapping = postalRegionMappings[countryCode]
  const postalCodesByCity = new Map<string, Set<string>>()
  for (const [sourceCode, cities] of Object.entries(regions)) {
    if ((mapping?.[sourceCode] || sourceCode) !== checkoutRegionCode) continue
    for (const city of cities) {
      const codes = postalCodesByCity.get(city.code) || new Set<string>()
      for (const postalCode of city.postalCodes) codes.add(postalCode)
      postalCodesByCity.set(city.code, codes)
    }
  }
  return Array.from(postalCodesByCity, ([code, postalCodes]) => ({ code, postalCodes: [...postalCodes] }))
}
