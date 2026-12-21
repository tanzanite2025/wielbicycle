import type { StripeExpressCheckoutElementShippingAddressChangeEvent } from '@stripe/stripe-js'
import { validateZipFormat } from '~/data/countries'
import { normalizeCheckoutStateProvinceCode } from '~/data/checkoutStateProvinceCatalog'

interface StripeExpressCheckoutAddress {
  name: string
  address: {
    line1: string
    line2?: string | null
    city: string
    state?: string
    postal_code: string
    country: string
  }
}

interface StripeExpressCheckoutPaymentDetails {
  email?: string
  phone?: string
  address?: StripeExpressCheckoutAddress['address']
}

const splitCustomerName = (value: string) => {
  const parts = String(value || '').trim().split(/\s+/).filter(Boolean)
  return {
    firstName: parts[0] || 'Customer',
    lastName: parts.length > 1 ? parts.slice(1).join(' ') : 'User',
  }
}

const normalizeCountryCode = (value: unknown) => String(value || '').trim().toUpperCase()

const normalizeStripeExpressCheckoutStateProvince = (countryCode: string, stateProvinceValue: unknown): string => {
  const originalValue = String(stateProvinceValue || '').trim()
  const normalizedValue = normalizeCheckoutStateProvinceCode(countryCode, originalValue)
  if (originalValue && !normalizedValue) {
    throw new Error('The selected state or province is not recognized. Please choose a valid address.')
  }
  return normalizedValue
}

export const buildOrderAddressFromStripeExpressCheckoutDetails = (
  addressDetails: StripeExpressCheckoutAddress | undefined,
  paymentDetails: StripeExpressCheckoutPaymentDetails | undefined,
  fallbackEmail: string,
) => {
  if (!addressDetails?.address?.line1 || !addressDetails.address.city || !addressDetails.address.country) {
    throw new Error('Apple Pay or Google Pay did not return a complete shipping address')
  }

  const name = splitCustomerName(addressDetails.name)
  const countryCode = normalizeCountryCode(addressDetails.address.country)
  if (!validateZipFormat(countryCode, String(addressDetails.address.postal_code || ''))) {
    throw new Error('Please check the postal code in your wallet address.')
  }
  const email = String(paymentDetails?.email || fallbackEmail || '').trim()
  const phone = String(paymentDetails?.phone || '').trim()
  if (!email || !phone) {
    throw new Error('Apple Pay or Google Pay did not return the required email and phone number')
  }

  return {
    first_name: name.firstName,
    last_name: name.lastName,
    address1: addressDetails.address.line1.trim(),
    address2: String(addressDetails.address.line2 || '').trim(),
    city: addressDetails.address.city.trim(),
    state: normalizeStripeExpressCheckoutStateProvince(countryCode, addressDetails.address.state),
    postal_code: String(addressDetails.address.postal_code || '').trim(),
    country: countryCode,
    phone,
    email,
  }
}

export const buildExpressCheckoutShippingQuoteAddress = (
  shippingEvent: StripeExpressCheckoutElementShippingAddressChangeEvent,
  fallbackEmail: string,
  fallbackPhone: string,
) => {
  const name = splitCustomerName(shippingEvent.name)
  const countryCode = normalizeCountryCode(shippingEvent.address.country)
  return {
    first_name: name.firstName,
    last_name: name.lastName,
    address1: '',
    city: shippingEvent.address.city,
    state: normalizeStripeExpressCheckoutStateProvince(countryCode, shippingEvent.address.state),
    postal_code: shippingEvent.address.postal_code,
    country: countryCode,
    phone: fallbackPhone,
    email: fallbackEmail,
  }
}
