import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, isFeatureFlagEnabled, makeSidebarFlag, resolveFeatureFlag } from '@/utils/featureFlags'
import type { PublicSettings } from '@/types'

vi.mock('@/api/admin/system', () => ({
  checkUpdates: vi.fn(),
}))

vi.mock('@/api/auth', () => ({
  getPublicSettings: vi.fn(),
}))

describe('FeatureFlags.subscription', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    delete (window as any).__APP_CONFIG__
  })

  it('reads subscription_enabled as an opt-out flag: visible before settings load', () => {
    expect(FeatureFlags.subscription.key).toBe('subscription_enabled')
    expect(FeatureFlags.subscription.mode).toBe('opt-out')
    expect(useAppStore().cachedPublicSettings).toBeNull()
    expect(isFeatureFlagEnabled(FeatureFlags.subscription)).toBe(true)
  })

  it('hides only when the backend explicitly sends false', () => {
    const store = useAppStore()
    const sidebarFlag = makeSidebarFlag(FeatureFlags.subscription)

    store.cachedPublicSettings = { subscription_enabled: false } as PublicSettings
    expect(sidebarFlag()).toBe(false)

    store.cachedPublicSettings = { subscription_enabled: true } as PublicSettings
    expect(sidebarFlag()).toBe(true)

    store.cachedPublicSettings = {} as PublicSettings
    expect(sidebarFlag()).toBe(true)
  })
})

describe('FeatureFlags.myOrders', () => {
  it('defaults to hidden and follows its explicit setting', () => {
    expect(FeatureFlags.myOrders.key).toBe('my_orders_enabled')
    expect(FeatureFlags.myOrders.mode).toBe('opt-in')
    expect(resolveFeatureFlag(null, FeatureFlags.myOrders)).toBe(false)
    expect(resolveFeatureFlag({ purchases_enabled: false }, FeatureFlags.myOrders)).toBe(false)
    expect(resolveFeatureFlag({ my_orders_enabled: false, payment_enabled: true, payment_balance_disabled: true }, FeatureFlags.myOrders)).toBe(false)
    expect(resolveFeatureFlag({ my_orders_enabled: true, payment_enabled: false, payment_balance_disabled: true }, FeatureFlags.myOrders)).toBe(true)
  })
})

describe('FeatureFlags.mySubscriptions', () => {
  it('keeps the personal entry visible on older sites and respects an explicit opt-out', () => {
    const flag = FeatureFlags.mySubscriptions
    expect(resolveFeatureFlag(null, flag)).toBe(true)
    expect(resolveFeatureFlag({ purchases_enabled: false, subscription_enabled: false }, flag)).toBe(true)
    expect(resolveFeatureFlag({ my_subscriptions_visible: false, subscription_enabled: true }, flag)).toBe(false)
    expect(resolveFeatureFlag({ my_subscriptions_visible: true, subscription_enabled: false }, flag)).toBe(true)
  })
})

describe('resolveFeatureFlag', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('reads an explicit boolean from the given settings object', () => {
    expect(resolveFeatureFlag({ subscription_enabled: false } as PublicSettings, FeatureFlags.subscription)).toBe(false)
    expect(resolveFeatureFlag({ subscription_enabled: true } as PublicSettings, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag({ available_channels_enabled: true } as PublicSettings, FeatureFlags.availableChannels)).toBe(true)
  })

  it('falls back to the declared mode when settings are missing or the key is absent', () => {
    expect(resolveFeatureFlag(undefined, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag(null, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag({} as PublicSettings, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag({} as PublicSettings, FeatureFlags.availableChannels)).toBe(false)
  })

  it('backs isFeatureFlagEnabled with the same resolution', () => {
    useAppStore().cachedPublicSettings = { subscription_enabled: false } as PublicSettings
    expect(isFeatureFlagEnabled(FeatureFlags.subscription)).toBe(false)
  })
})

describe('FeatureFlags.mcp', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    delete (window as any).__APP_CONFIG__
  })

  it('stays hidden unless the deployment explicitly enables MCP', () => {
    expect(FeatureFlags.mcp.key).toBe('mcp_enabled')
    expect(FeatureFlags.mcp.mode).toBe('opt-in')
    expect(isFeatureFlagEnabled(FeatureFlags.mcp)).toBe(false)
    expect(resolveFeatureFlag({} as PublicSettings, FeatureFlags.mcp)).toBe(false)
    expect(resolveFeatureFlag({ mcp_enabled: false } as PublicSettings, FeatureFlags.mcp)).toBe(false)
    expect(resolveFeatureFlag({ mcp_enabled: true } as PublicSettings, FeatureFlags.mcp)).toBe(true)
  })
})
