import { describe, expect, it } from 'vitest'
import { fpxLogisticsAdminApi } from './fpxLogisticsAdminApi'
import { shippingServiceCollectionReferenceApi } from './shippingServiceCollectionReferenceApi'
import { shippingApi } from './shipping'

describe('logistics API module boundaries', () => {
  it('keeps generic shipping API free of carrier-domain operations', () => {
    expect(Object.keys(shippingApi)).not.toEqual(expect.arrayContaining([
      'getFpxApiConfig',
      'listFpxChannels',
    ]))
  })

  it('keeps full carrier operations out of the cross-domain collection reference API', () => {
    expect(Object.keys(shippingServiceCollectionReferenceApi)).toEqual(['listFpxPublishedCollection'])
  })

  it('keeps 4PX operations in their own module', () => {
    expect(Object.keys(fpxLogisticsAdminApi)).toContain('listFpxChannels')
    expect(Object.keys(fpxLogisticsAdminApi)).not.toContain('listFpxPublishedCollection')
  })
})
