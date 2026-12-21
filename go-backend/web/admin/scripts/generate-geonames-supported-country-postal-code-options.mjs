import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

// Refresh files from https://download.geonames.org/export/zip/, extract each
// country text file, then pass arguments such as US=C:\\data\\US.txt. Taiwan
// can be supplied as a compatible tab-separated file generated from official
// postal data. GeoNames data is licensed under CC BY 4.0.
const scriptDirectory = dirname(fileURLToPath(import.meta.url))
const adminDirectory = resolve(scriptDirectory, '..')
const countryFileArguments = process.argv.slice(2)

if (countryFileArguments.length === 0) {
  throw new Error('Pass one or more country file arguments in the form US=C:\\data\\US.txt.')
}

const outputFilePath = resolve(adminDirectory, '../../internal/pkg/checkoutaddress/geonames-supported-country-postal-code-options.json')
// Allow refreshing just CN.txt (or any other input) without dropping the other catalogs.
let postalDataByCountry = {}
try {
  postalDataByCountry = JSON.parse(await readFile(outputFilePath, 'utf8'))
} catch (error) {
  if (error.code !== 'ENOENT') throw error
}

// GeoNames admin1 identifiers are different from the province codes used by checkout.
const chinaCheckoutProvinceByGeoNamesCode = {
  '01': 'AH', '02': 'ZJ', '03': 'JX', '04': 'JS', '05': 'JL', '06': 'QH',
  '07': 'FJ', '08': 'HL', '09': 'HA', '10': 'HE', '11': 'HN', '12': 'HB',
  '13': 'XJ', '14': 'XZ', '15': 'GS', '16': 'GX', '18': 'GZ', '19': 'LN',
  '20': 'NM', '21': 'NX', '22': 'BJ', '23': 'SH', '24': 'SX', '25': 'SD',
  '26': 'SN', '28': 'TJ', '29': 'YN', '30': 'GD', '31': 'HI', '32': 'SC', '33': 'CQ',
}
// Prefecture names from modood/Administrative-divisions-of-China dist/cities.json,
// supplemented with the GeoNames identifiers for municipalities and direct-administered counties.
const chineseCityNames = JSON.parse(await readFile(new URL('./chinese-city-names-by-postal-source-administrative-code.json', import.meta.url), 'utf8'))

for (const countryFileArgument of countryFileArguments) {
  const separatorIndex = countryFileArgument.indexOf('=')
  if (separatorIndex <= 0) throw new Error(`Invalid country file argument: ${countryFileArgument}`)
  const countryCode = countryFileArgument.slice(0, separatorIndex).trim().toUpperCase()
  const sourceFilePath = countryFileArgument.slice(separatorIndex + 1)
  const sourceText = await readFile(resolve(sourceFilePath), 'utf8')
  const regions = new Map()
  const citiesByState = new Map()

  for (const row of sourceText.split(/\r?\n/)) {
    if (!row) continue
    const columns = row.split('\t')
    const postalCode = columns[1]?.trim()
    // GeoNames column 6 is the country-specific second level administrative
    // area. Fall back to the place name when a second level area is absent.
    let cityName = columns[5]?.trim() || columns[2]?.trim()
    let regionName = columns[3]?.trim()
    let stateCode = columns[4]?.trim().toUpperCase()
    if (columns[0] !== countryCode) throw new Error(`Unexpected country in ${sourceFilePath}`)
    if (countryCode === 'CN') {
      stateCode = chinaCheckoutProvinceByGeoNamesCode[stateCode]
      cityName = chineseCityNames[columns[6]]
      if (!cityName && columns[2] === 'Nanhui District' && stateCode === 'SH') cityName = '上海市'
      if (!cityName && columns[2] === 'Morin Dawa Daur Autonomous Banner' && stateCode === 'NM') cityName = '呼伦贝尔市'
      if (!stateCode || !cityName || !/^\d{6}$/.test(postalCode)) throw new Error(`Unmapped CN record: ${row}`)
      // Several Inner Mongolia rows contain a conflicting province name in column 4.
      if (stateCode === 'NM') regionName = 'Inner Mongolia'
    }
    if (!postalCode || !stateCode) continue

    regions.set(stateCode, regionName || stateCode)
    if (cityName) {
      const cities = citiesByState.get(stateCode) || new Map()
      const cityPostalCodes = cities.get(cityName) || new Set()
      cityPostalCodes.add(postalCode)
      cities.set(cityName, cityPostalCodes)
      citiesByState.set(stateCode, cities)
    }
  }

  postalDataByCountry[countryCode] = {
    regions: Object.fromEntries([...regions.entries()].sort(([left], [right]) => left.localeCompare(right)).map(([code, name]) => [code, { code, name }])),
    citiesByState: Object.fromEntries([...citiesByState.entries()].sort(([left], [right]) => left.localeCompare(right)).map(([stateCode, cities]) => [stateCode, [...cities.entries()].sort(([left], [right]) => left.localeCompare(right)).map(([name, postalCodes]) => ({ code: name, name, postalCodes: [...postalCodes].sort() }))])),
  }
}


const checkoutRegionMappings = JSON.parse(await readFile(resolve(adminDirectory, 'src/data/checkoutRegionCodesByGeoNamesPostalRegion.json'), 'utf8'))
for (const [country, catalog] of Object.entries(postalDataByCountry)) {
  catalog.checkoutRegionCodes = checkoutRegionMappings[country] || {}
}
await mkdir(dirname(outputFilePath), { recursive: true })
await writeFile(outputFilePath, `${JSON.stringify(postalDataByCountry)}\n`)
process.stdout.write(`Wrote GeoNames postal code options for ${Object.keys(postalDataByCountry).length} countries.\n`)
