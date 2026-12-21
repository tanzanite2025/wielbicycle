import { createRenderer, ref, ssrContextKey } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import Marketing from './Marketing.vue'
import axios from '@/utils/axios'
import type { CouponForm, CouponErrors } from '@/components/admin/marketing/CouponEditorDialog.vue'

vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ hasPermission: () => true }) }))
vi.mock('@/composables/useRouteTab', () => ({ useRouteTab: ({ defaultValue }: {defaultValue: string}) => ref(defaultValue) }))
vi.mock('@/utils/axios', () => ({ default: { get: vi.fn(), post: vi.fn(), put: vi.fn() } }))
vi.mock('vue-sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }))
vi.mock('@/components/admin/marketing/MarketingEditorDialogs.vue', () => ({ default: {} }))
vi.mock('@/components/admin/marketing/MarketingTabsPanel.vue', () => ({ default: {} }))

const renderer = createRenderer<object, object>({
  createElement: () => ({}), createComment: () => ({}), createText: () => ({}),
  insert() {}, remove() {}, patchProp() {}, setText() {}, setElementText() {},
  parentNode: () => null, nextSibling: () => null,
})

describe('Coupon editor save', () => {
  it('keeps over-precision values in the editor and only sends exact minor units', async () => {
    vi.mocked(axios.get).mockResolvedValue({ data: { data: { analysis: {} } } })
    const app = renderer.createApp({ ...Marketing, render: () => null })
    app.provide(ssrContextKey, {})
    const instance = app.mount({}).$ as unknown as { setupState: {
      couponForm: CouponForm; couponErrors: CouponErrors; submitCouponForm: () => Promise<void>
    } }
    try {
      const { couponForm, couponErrors, submitCouponForm } = instance.setupState
      Object.assign(couponForm, { code: 'TEST', value: '10', max_discount: '0.004',
        start_date: '2026-01-01T00:00', end_date: '2027-01-01T00:00' })
      await submitCouponForm()
      expect(couponErrors.max_discount).toBeTruthy()
      expect(couponForm.max_discount).toBe('0.004')
      expect(axios.post).not.toHaveBeenCalled()
      couponForm.max_discount = '0.01'
      await submitCouponForm()
      expect(axios.post).toHaveBeenCalledWith('/api/admin/marketing/coupons', expect.objectContaining({ max_discount_minor: 1 }))
      couponForm.max_discount = '0'
      await submitCouponForm()
      expect(axios.post).toHaveBeenCalledWith('/api/admin/marketing/coupons', expect.objectContaining({ max_discount_minor: 0 }))
    } finally { app.unmount() }
  })
})
