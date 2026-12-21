import { readFileSync } from 'node:fs'
import { allCountries } from 'country-region-data'
import { describe, expect, it } from 'vitest'
import regionMappings from './checkoutRegionCodesByGeoNamesPostalRegion.json'
import { getPostalCitiesForCheckoutRegion } from './getPostalCitiesForCheckoutRegion'

const catalog = JSON.parse(readFileSync(
  new URL('../../../../internal/pkg/checkoutaddress/geonames-supported-country-postal-code-options.json', import.meta.url),
  'utf8',
)) as Record<string, { citiesByState: Record<string, { code: string; postalCodes: string[] }[]> }>

describe('checkout region codes used by destination tax rules', () => {
  it('resolves Tokyo and Hyogo to separate postal suggestions despite overlapping source codes', () => {
    const tokyo = getPostalCitiesForCheckoutRegion('JP', '13', catalog.JP.citiesByState)
    const hyogo = getPostalCitiesForCheckoutRegion('JP', '28', catalog.JP.citiesByState)
    expect(tokyo.find(city => city.code === 'Adachi Ku')?.postalCodes).toContain('120-0001')
    expect(tokyo.some(city => city.code === 'Akashi Shi')).toBe(false)
    expect(hyogo.find(city => city.code === 'Akashi Shi')?.postalCodes).toContain('673-0001')
  })

  it('combines both postal source codes for a Swedish county without duplicate suggestions', () => {
    const cities = getPostalCitiesForCheckoutRegion('SE', 'AB', {
      '26': [{ code: 'Stockholm', postalCodes: ['100 01'] }],
      AB: [{ code: 'Stockholm', postalCodes: ['100 01', '100 02'] }],
    })
    expect(cities).toEqual([{ code: 'Stockholm', postalCodes: ['100 01', '100 02'] }])
  })

  it('maps every translated postal region to a selectable checkout subdivision and the same migration decision', () => {
    const migration = readFileSync(new URL(
      '../../../../migrations/532_normalize_destination_tax_rule_region_codes.up.sql', import.meta.url,
    ), 'utf8')
    for (const [countryCode, mapping] of Object.entries(regionMappings)) {
      const checkoutCodes = allCountries.find(([, country]) => country === countryCode)![2].map(([, code]) => code)
      for (const [sourceCode, checkoutCode] of Object.entries(mapping)) {
        expect(checkoutCodes).toContain(checkoutCode)
        if (checkoutCode !== sourceCode) {
          expect(migration).toContain(`('${countryCode}', '${sourceCode}', '${checkoutCode}', ${checkoutCodes.includes(sourceCode)})`)
        }
      }
    }
  })
})
