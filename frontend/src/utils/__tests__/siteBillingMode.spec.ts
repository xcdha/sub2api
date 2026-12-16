import { describe, it, expect } from 'vitest'
import {
  SITE_BILLING_MODES,
  billingModeToSettings,
  canPurchase,
  paymentReturnLink,
  resolveSiteBillingMode,
} from '@/utils/siteBillingMode'

describe('paymentReturnLink', () => {
  it.each([
    [true, true, '/purchase', 'payment.result.backToRecharge'],
    [true, false, '/purchase', 'payment.result.backToRecharge'],
    [false, true, '/orders', 'payment.result.viewOrders'],
    [false, false, '/home', 'payment.result.backToHome'],
  ] as const)('chooses the available destination with purchases=%s and history=%s', (purchases, orders, path, label) => {
    expect(paymentReturnLink({ payment_enabled: true, purchases_enabled: purchases, my_orders_enabled: orders }))
      .toEqual({ path, label })
  })
})

describe('canPurchase', () => {
  it.each(SITE_BILLING_MODES)('handles the purchases and payment switches independently in %s', mode => {
    const settings = billingModeToSettings(mode)
    expect(canPurchase({ ...settings, payment_enabled: true })).toBe(true)
    expect(canPurchase({ ...settings, payment_enabled: true, purchases_enabled: false })).toBe(false)
    expect(canPurchase({ ...settings, payment_enabled: false, purchases_enabled: true })).toBe(false)
    expect(canPurchase({ ...settings, payment_enabled: true, purchases_enabled: true })).toBe(true)
  })

  it('hides a purchase entry with neither method available', () => {
    expect(canPurchase({ subscription_enabled: false, payment_balance_disabled: true })).toBe(false)
  })
})

describe('resolveSiteBillingMode', () => {
  it('defaults to recharge & subscription when settings are missing or empty', () => {
    expect(resolveSiteBillingMode(undefined)).toBe('recharge_and_subscription')
    expect(resolveSiteBillingMode(null)).toBe('recharge_and_subscription')
    expect(resolveSiteBillingMode({})).toBe('recharge_and_subscription')
  })

  it('maps the two backend switches onto the three modes', () => {
    expect(resolveSiteBillingMode({ subscription_enabled: true, payment_balance_disabled: false })).toBe('recharge_and_subscription')
    expect(resolveSiteBillingMode({ subscription_enabled: false, payment_balance_disabled: false })).toBe('recharge_only')
    expect(resolveSiteBillingMode({ subscription_enabled: true, payment_balance_disabled: true })).toBe('subscription_only')
  })

  it('treats the API-only "both disabled" combination as recharge only', () => {
    expect(resolveSiteBillingMode({ subscription_enabled: false, payment_balance_disabled: true })).toBe('recharge_only')
  })

  it('round-trips every mode through billingModeToSettings', () => {
    for (const mode of SITE_BILLING_MODES) {
      expect(resolveSiteBillingMode(billingModeToSettings(mode))).toBe(mode)
    }
  })

  it('never produces the both-disabled combination', () => {
    for (const mode of SITE_BILLING_MODES) {
      const settings = billingModeToSettings(mode)
      expect(settings.subscription_enabled || !settings.payment_balance_disabled).toBe(true)
    }
  })
})
