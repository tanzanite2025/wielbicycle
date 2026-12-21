import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { allCountries } from 'country-region-data'
import {
  buildExpressCheckoutShippingQuoteAddress,
  buildOrderAddressFromStripeExpressCheckoutDetails,
} from '../app/utils/stripeExpressCheckoutShippingAndBillingAddresses'
import { COUNTRIES, validateZipFormat } from '../app/data/countries'
import {
  getCheckoutStateProvinceOptions,
  normalizeCheckoutStateProvinceCode,
} from '../app/data/checkoutStateProvinceCatalog'

for (const country of ['HK', 'AE', 'MO', 'QA']) assert.equal(validateZipFormat(country, ''), true)
assert.equal(validateZipFormat('US', ''), false)
assert.equal(validateZipFormat('TW', '521001'), true)
const unitedStatesOptions = getCheckoutStateProvinceOptions('US')
assert.ok(unitedStatesOptions.some(option => option.code === 'CA' && option.name === 'California'))
assert.equal(normalizeCheckoutStateProvinceCode('US', 'CA'), 'CA')
assert.equal(normalizeCheckoutStateProvinceCode('US', 'US-CA'), 'CA')
assert.equal(normalizeCheckoutStateProvinceCode('US', 'CA-ON'), '')
assert.equal(normalizeCheckoutStateProvinceCode('US', 'California'), 'CA')
assert.equal(normalizeCheckoutStateProvinceCode('US', ' california '), 'CA')
assert.equal(normalizeCheckoutStateProvinceCode('CA', 'Ontario'), 'ON')
assert.equal(normalizeCheckoutStateProvinceCode('US', 'Unknown Region'), '')
assert.equal(normalizeCheckoutStateProvinceCode('ZZ', 'Unknown Region'), '')
assert.equal(normalizeCheckoutStateProvinceCode('US', ''), '')

for (const country of COUNTRIES) {
  const sourceCountry = allCountries.find(([, countryCode]) => countryCode === country.code)
  const expectedOptions = (sourceCountry?.[2] || [])
    .filter(([, regionCode]) => regionCode.trim() !== '')
    .map(([name, code]) => ({ code, name }))
  assert.deepEqual(
    getCheckoutStateProvinceOptions(country.code),
    expectedOptions,
    `${country.code} must expose the same regions as the source country catalog`,
  )
}

const storefrontRoot = process.cwd()
const readStorefrontFile = (filePath: string): string => (
  fs.readFileSync(path.resolve(storefrontRoot, filePath), 'utf8')
)

const checkoutModalSource = readStorefrontFile('app/components/CheckoutModal.vue')
assert.match(checkoutModalSource, /getCheckoutStateProvinceOptions\(form\.value\.country\)/)
assert.match(checkoutModalSource, /state: normalizeCheckoutStateProvinceCode\(addressForm\.country, addressForm\.state\)/)
assert.doesNotMatch(checkoutModalSource, /StateProvinceLegacyValue/)
assert.match(checkoutModalSource, /v-else[\s\S]*?disabled[\s\S]*?placeholder/)

const shippingAddress = { country: 'US', state: 'California', city: 'Oakland', postal_code: '94601', line1: '10 Main St' }
const paymentDetails = { email: 'buyer@example.test', phone: '5550100' }
assert.throws(() => buildOrderAddressFromStripeExpressCheckoutDetails({ name: 'Test Buyer', address: {
  ...shippingAddress, state: '',
} }, paymentDetails, ''), /state or province/)
for (const state of ['California', 'CA', 'Unknown Region']) {
  const address = { ...shippingAddress, state }
  const quoteAddress = () => buildExpressCheckoutShippingQuoteAddress(
    { name: 'Test Buyer', address, resolve() {}, reject() {} }, paymentDetails.email, paymentDetails.phone,
  )
  const orderAddress = () => buildOrderAddressFromStripeExpressCheckoutDetails({ name: 'Test Buyer', address }, paymentDetails, '')
  if (state === 'Unknown Region') {
    assert.throws(quoteAddress, /state or province/)
    assert.throws(orderAddress, /state or province/)
  } else {
    assert.equal(quoteAddress().state, 'CA')
    assert.equal(orderAddress().state, 'CA')
  }
}

console.log('Checkout state and province codes resolve consistently.')
