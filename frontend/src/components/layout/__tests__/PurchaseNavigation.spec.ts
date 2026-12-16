import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import AppSidebar from '../AppSidebar.vue'
import SubscriptionsView from '@/views/user/SubscriptionsView.vue'
import { billingModeToSettings } from '@/utils/siteBillingMode'

const app = reactive({
  cachedPublicSettings: { payment_enabled: true, purchases_enabled: true, my_subscriptions_visible: true, my_orders_enabled: true, checkin_enabled: true, ...billingModeToSettings('recharge_and_subscription') },
  publicSettingsLoaded: true,
  sidebarScrollTop: 0,
})
const auth = reactive({ isAdmin: false, isSimpleMode: false })
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores', () => ({
  useAppStore: () => app,
  useAuthStore: () => auth,
  useOnboardingStore: () => ({}),
  useAdminSettingsStore: () => ({ customMenuItems: [], fetch: vi.fn() }),
}))
vi.mock('@/api/subscriptions', () => ({
  default: { getMySubscriptions: async () => [
    { id: 1, group_id: 1, status: 'active', group: { name: 'Existing plan', platform: 'openai' } },
  ] },
}))
vi.mock('vue-router', () => ({ useRoute: () => ({ path: '/dashboard' }), useRouter: () => ({ push: vi.fn() }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/composables/useBatchImageAccess', () => ({ useBatchImageAccess: () => ({ canUseBatchImage: { value: false }, refreshBatchImageAccess: vi.fn() }) }))
vi.mock('@/composables/useSiteTheme', () => ({ useSiteColorMode: () => ({ isDark: false, toggle: vi.fn() }) }))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))

enableAutoUnmount(afterEach)
beforeEach(() => {
  auth.isAdmin = false
  app.cachedPublicSettings = { payment_enabled: true, purchases_enabled: true, my_subscriptions_visible: true, my_orders_enabled: true, checkin_enabled: true, ...billingModeToSettings('recharge_and_subscription') }
})

describe('personal purchase navigation', () => {
  it.each([false, true])('controls personal orders and subscriptions independently across all billing modes (admin=%s)', async isAdmin => {
    auth.isAdmin = isAdmin
    const sidebar = mount(AppSidebar, { global: { stubs: {
      Icon: true,
      RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
    } } })
    const checkinPath = sidebar.get('a[href="/checkin"] svg path').attributes('d')
    const redeemPath = sidebar.get('a[href="/redeem"] svg path').attributes('d')
    expect(checkinPath).not.toBe(redeemPath)
    if (isAdmin) {
      const adminCheckinPath = sidebar.get('a[href="/admin/checkins"] svg path').attributes('d')
      expect(adminCheckinPath).not.toBe(checkinPath)
      expect(adminCheckinPath).not.toBe(redeemPath)
    }
    for (const [mode, label] of [
      ['recharge_only', 'nav.recharge'],
      ['subscription_only', 'nav.subscribe'],
      ['recharge_and_subscription', 'nav.buySubscription'],
    ] as const) {
      Object.assign(app.cachedPublicSettings, billingModeToSettings(mode))
      for (const purchases of [true, false]) {
        app.cachedPublicSettings.purchases_enabled = purchases
        for (const showSubscriptions of [false, true]) {
          app.cachedPublicSettings.my_subscriptions_visible = showSubscriptions
          for (const showOrders of [false, true]) {
            app.cachedPublicSettings.my_orders_enabled = showOrders
            await nextTick()
            expect(sidebar.find('a[href="/purchase"]').exists()).toBe(purchases)
            if (purchases) expect(sidebar.get('a[href="/purchase"]').text()).toBe(label)
            expect(sidebar.find('a[href="/orders"]').exists()).toBe(showOrders)
            expect(sidebar.find('a[href="/subscriptions"]').exists()).toBe(showSubscriptions)
            if (isAdmin) expect(sidebar.find('a[href="/admin/subscriptions"]').exists()).toBe(mode !== 'recharge_only')
          }
        }
      }
    }
    app.cachedPublicSettings.payment_enabled = false
    for (const showOrders of [true, false]) {
      app.cachedPublicSettings.my_orders_enabled = showOrders
      await nextTick()
      expect(sidebar.find('a[href="/purchase"]').exists()).toBe(false)
      expect(sidebar.find('a[href="/orders"]').exists()).toBe(showOrders)
    }
    expect(sidebar.get('a[href="/subscriptions"]').text()).toBe('nav.mySubscriptions')
  })

  it('shows an existing plan but only offers renewal while subscription purchases are available', async () => {
    const view = mount(SubscriptionsView, { global: { stubs: { Icon: true } } })
    await flushPromises()
    expect(view.text()).toContain('payment.renewNow')
    for (const [purchases_enabled, subscription_enabled, payment_enabled] of [
      [false, true, true], [true, false, true], [true, true, false],
    ]) {
      Object.assign(app.cachedPublicSettings, { purchases_enabled, subscription_enabled, payment_enabled })
      await nextTick()
      expect(view.text()).toContain('Existing plan')
      expect(view.text()).not.toContain('payment.renewNow')
    }
  })
})
