import { allCountries } from 'country-region-data'

// Checkout and tax rules use the same country-specific region codes.
export interface CheckoutStateProvinceOption {
  code: string
  name: string
}

const checkoutStateProvinceOptionsByCountryCode = new Map<string, CheckoutStateProvinceOption[]>()
export const checkoutAddressCountryCodes = allCountries.map(([, code]) => code)

for (const [, countryCode, regions] of allCountries) {
  checkoutStateProvinceOptionsByCountryCode.set(
    countryCode.toUpperCase(),
    regions
      .filter(([, regionCode]) => regionCode.trim() !== '')
      .map(([name, code]) => ({ code, name })),
  )
}

const normalizeCheckoutStateProvinceValueForComparison = (value: string): string => (
  value
    .normalize('NFKD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[^\p{L}\p{N}]/gu, '')
    .toUpperCase()
)

export const getCheckoutStateProvinceOptions = (countryCode: string): CheckoutStateProvinceOption[] => (
  checkoutStateProvinceOptionsByCountryCode.get(String(countryCode || '').trim().toUpperCase()) || []
)

export const normalizeCheckoutStateProvinceCode = (countryCode: string, stateProvinceValue: string): string => {
  const originalValue = String(stateProvinceValue || '').trim()
  if (!originalValue) return ''

  const options = getCheckoutStateProvinceOptions(countryCode)
  if (!options.length) return ''

  const countryPrefix = countryCode.trim().toUpperCase() + '-'
  if (originalValue.toUpperCase().startsWith(countryPrefix)) {
    const subdivision = originalValue.slice(countryPrefix.length).toUpperCase()
    return options.find(option => option.code.toUpperCase() === subdivision)?.code || ''
  }
  const comparableValue = normalizeCheckoutStateProvinceValueForComparison(originalValue)
  if (!comparableValue) return ''
  const matchingOption = options.find(option => (
    normalizeCheckoutStateProvinceValueForComparison(option.code) === comparableValue ||
    normalizeCheckoutStateProvinceValueForComparison(option.name) === comparableValue
  ))

  return matchingOption?.code || ''
}
