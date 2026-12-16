import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import UserOrdersView from '../UserOrdersView.vue'
import Select from '@/components/common/Select.vue'
import Pagination from '@/components/common/Pagination.vue'

const appState = reactive({
  cachedPublicSettings: { my_orders_enabled: true, payment_enabled: false, purchases_enabled: false },
  showError: vi.fn(),
  fetchPublicSettings: vi.fn(),
})
const api = vi.hoisted(() => ({ getMyOrders: vi.fn(), getRefundEligibleProviders: vi.fn() }))
vi.mock('@/api/payment', () => ({ paymentAPI: api }))
vi.mock('@/stores', () => ({ useAppStore: () => appState }))
const routerPush = vi.hoisted(() => vi.fn())
vi.mock('vue-router', () => ({ useRouter: () => ({ push: routerPush }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.clearAllMocks()
  appState.cachedPublicSettings.my_orders_enabled = true
  appState.fetchPublicSettings.mockReset()
  appState.fetchPublicSettings.mockImplementation(async () => {
    appState.cachedPublicSettings.my_orders_enabled = true
    return { ...appState.cachedPublicSettings }
  })
  api.getMyOrders.mockResolvedValue({ data: { items: [], total: 100 } })
  api.getRefundEligibleProviders.mockResolvedValue({ data: { provider_instance_ids: [] } })
})

async function openOrders() {
  const wrapper = mount(UserOrdersView, {
    global: { stubs: {
      AppLayout: { template: '<div><slot /></div>' },
      OrderTable: true, BaseDialog: true, Icon: true, Pagination: true, teleport: true
    } }
  })
  await flushPromises()
  wrapper.getComponent(Pagination).vm.$emit('update:page', 4)
  await flushPromises()
  return wrapper
}

describe('my orders visibility switch', () => {
  it('shows a themed inline unavailable panel and skips order APIs while disabled', async () => {
    appState.cachedPublicSettings.my_orders_enabled = false
    const wrapper = mount(UserOrdersView, { global: { stubs: {
      AppLayout: { template: '<main><slot /></main>' }, Icon: true,
    } } })
    await flushPromises()
    expect(wrapper.get('[data-testid="my-orders-disabled-panel"]').text()).toContain('payment.myOrdersDisabledTitle')
    expect(wrapper.text()).toContain('payment.myOrdersDisabledDescription')
    expect(wrapper.findAll('button')).toHaveLength(1)
    expect(routerPush).not.toHaveBeenCalled()
    expect(wrapper.findComponent(Select).exists()).toBe(false)
    expect(wrapper.findComponent(Pagination).exists()).toBe(false)
    expect(api.getMyOrders).not.toHaveBeenCalled()
    expect(api.getRefundEligibleProviders).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="my-orders-refresh-settings"]').trigger('click')
    await flushPromises()
    expect(appState.fetchPublicSettings).toHaveBeenCalledWith(true)
    expect(routerPush).not.toHaveBeenCalled()
    expect(appState.cachedPublicSettings.my_orders_enabled).toBe(true)
    expect(api.getMyOrders).toHaveBeenCalledOnce()
    expect(api.getRefundEligibleProviders).toHaveBeenCalledOnce()
    expect(wrapper.findComponent(Select).exists()).toBe(true)
    wrapper.unmount()
  })

  it('keeps the disabled view on a failed check and a confirmed closed setting', async () => {
    appState.cachedPublicSettings.my_orders_enabled = false
    appState.fetchPublicSettings.mockResolvedValueOnce(null).mockResolvedValueOnce({ my_orders_enabled: false })
    const wrapper = mount(UserOrdersView, { global: { stubs: {
      AppLayout: { template: '<main><slot /></main>' }, Icon: true,
    } } })
    const check = wrapper.get('[data-testid="my-orders-refresh-settings"]')
    await check.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('payment.myOrdersCheckFailed')
    await check.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('payment.myOrdersStillClosed')
    expect(api.getMyOrders).not.toHaveBeenCalled()
    expect(api.getRefundEligibleProviders).not.toHaveBeenCalled()
    expect(routerPush).not.toHaveBeenCalled()
  })

  it('closes a stale open tab when the order API reports the feature is off', async () => {
    const wrapper = await openOrders()
    api.getMyOrders.mockRejectedValueOnce({ status: 403, reason: 'MY_ORDERS_DISABLED' })
    await wrapper.get('[title="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="my-orders-disabled-panel"]').exists()).toBe(true)
    expect(wrapper.findComponent(Select).exists()).toBe(false)
    expect(appState.showError).not.toHaveBeenCalled()
    expect(routerPush).not.toHaveBeenCalled()
  })

  it('ignores late responses after disabling and re-enabling history', async () => {
    const wrapper = await openOrders()
    let finish!: (result: unknown) => void
    api.getMyOrders.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    await wrapper.get('[title="common.refresh"]').trigger('click')
    appState.cachedPublicSettings.my_orders_enabled = false
    await flushPromises()
    expect(wrapper.findComponent(Pagination).exists()).toBe(false)
    appState.cachedPublicSettings.my_orders_enabled = true
    await flushPromises()
    finish({ data: { items: [], total: 777 } })
    await flushPromises()
    expect(wrapper.getComponent(Pagination).props('total')).toBe(100)
    expect(wrapper.getComponent(Pagination).props('page')).toBe(1)
  })

  it('clears the order view when its switch turns off while the page is mounted', async () => {
    const wrapper = await openOrders()
    expect(api.getMyOrders).toHaveBeenCalled()
    appState.cachedPublicSettings.my_orders_enabled = false
    await flushPromises()
    expect(wrapper.find('[data-testid="my-orders-disabled-panel"]').exists()).toBe(true)
    expect(wrapper.findComponent(Pagination).exists()).toBe(false)
    expect(api.getMyOrders).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})

describe('order status filtering', () => {
  it('loads the first page with the selected status', async () => {
    const wrapper = await openOrders()
    const select = wrapper.getComponent(Select)
    await select.get('button').trigger('click')
    await select.findAll('[role="option"]').find(option => option.text() === 'payment.status.pending')!.trigger('click')
    await flushPromises()
    expect(api.getMyOrders).toHaveBeenLastCalledWith({ page: 1, page_size: 20, status: 'PENDING' })
    expect(wrapper.getComponent(Pagination).props('page')).toBe(1)
    expect(api.getMyOrders).toHaveBeenCalledTimes(3)
  })

  it('keeps the current page on manual refresh', async () => {
    const wrapper = await openOrders()
    await wrapper.get('[title="common.refresh"]').trigger('click')
    await flushPromises()
    expect(api.getMyOrders).toHaveBeenLastCalledWith({ page: 4, page_size: 20, status: undefined })
  })
})
