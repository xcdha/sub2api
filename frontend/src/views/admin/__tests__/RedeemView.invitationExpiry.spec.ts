import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import RedeemView from '../RedeemView.vue'

const {
  listRedeemCodes,
  generateRedeemCodes,
  batchUpdateRedeemCodes,
  updateRedeemCode,
  listRedemptions,
  getAllGroups,
  showSuccess,
  showError,
  showInfo
} = vi.hoisted(() => ({
  listRedeemCodes: vi.fn(),
  generateRedeemCodes: vi.fn(),
  batchUpdateRedeemCodes: vi.fn(),
  updateRedeemCode: vi.fn(),
  listRedemptions: vi.fn(),
  getAllGroups: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  showInfo: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    redeem: {
      list: listRedeemCodes,
      generate: generateRedeemCodes,
      delete: vi.fn(),
      batchDelete: vi.fn(),
      batchUpdate: batchUpdateRedeemCodes,
      update: updateRedeemCode,
      listRedemptions,
      exportCodes: vi.fn()
    },
    groups: { getAll: getAllGroups }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError, showInfo })
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn() })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  const labels: Record<string, string> = {
    'admin.redeem.invitation': 'Invitation',
    'admin.redeem.balance': 'Balance',
    'admin.redeem.concurrency': 'Concurrency',
    'admin.redeem.subscription': 'Subscription',
    'admin.redeem.neverExpires': 'Never expires',
    'admin.redeem.customExpiry': 'Custom'
  }
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) => {
        if (key === 'admin.redeem.expiryPresetDays') return `${params?.days} days`
        return labels[key] ?? key
      }
    })
  }
})

const makeInvitationCode = (overrides: Record<string, unknown> = {}) => ({
  id: 41,
  code: 'INVITE-MULTI-USE',
  type: 'invitation',
  value: 0,
  max_uses: 10,
  used_count: 4,
  status: 'active',
  used_by: null,
  used_at: null,
  created_at: '2026-01-01T00:00:00Z',
  expires_at: null,
  source: 'admin_generated',
  ...overrides
})

const DataTableStub = {
  props: ['columns', 'data'],
  template: `
    <table>
      <thead><tr><th v-for="column in columns" :key="column.key">{{ column.label }}</th></tr></thead>
      <tbody>
        <tr v-for="row in data" :key="row.id">
          <td v-for="column in columns" :key="column.key">
            <slot :name="'cell-' + column.key" :row="row" :value="row[column.key]">
              {{ row[column.key] }}
            </slot>
          </td>
        </tr>
      </tbody>
    </table>
  `
}

const stubs = {
  AppLayout: { template: '<div><slot /></div>' },
  TablePageLayout: {
    template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
  },
  DataTable: DataTableStub,
  Pagination: true,
  ConfirmDialog: true,
  GroupBadge: true,
  GroupOptionItem: true,
  Icon: true,
  Teleport: true
}

const originalShowPickerDescriptor = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'showPicker')
const mountView = () => mount(RedeemView, { attachTo: document.body, global: { stubs } })

const chooseSelectOption = async (wrapper: ReturnType<typeof mountView>, testId: string, label: string) => {
  await wrapper.get(`[data-test="${testId}"] .select-trigger`).trigger('click')
  await flushPromises()
  const option = wrapper.findAll('[role="option"]').find((item) => item.text().trim() === label)
  expect(option, `option ${label} should be available`).toBeDefined()
  await option!.trigger('click')
  await flushPromises()
}

describe('admin RedeemView invitation use limits and expiry controls', () => {
  let rows: ReturnType<typeof makeInvitationCode>[]

  beforeEach(() => {
    localStorage.clear()
    document.body.innerHTML = ''
    vi.spyOn(Date, 'now').mockReturnValue(Date.UTC(2026, 1, 1, 12, 0, 0))

    rows = [makeInvitationCode()]
    listRedeemCodes.mockReset().mockImplementation(async () => ({
      items: rows,
      total: rows.length,
      page: 1,
      page_size: 20,
      pages: 1
    }))
    generateRedeemCodes.mockReset().mockResolvedValue([makeInvitationCode()])
    batchUpdateRedeemCodes.mockReset().mockResolvedValue({ updated: 1, message: 'ok' })
    updateRedeemCode.mockReset().mockResolvedValue({ id: 41 })
    listRedemptions.mockReset().mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
    getAllGroups.mockReset().mockResolvedValue([])
    showSuccess.mockReset()
    showError.mockReset()
    showInfo.mockReset()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    if (originalShowPickerDescriptor) {
      Object.defineProperty(HTMLInputElement.prototype, 'showPicker', originalShowPickerDescriptor)
    } else {
      Reflect.deleteProperty(HTMLInputElement.prototype, 'showPicker')
    }
    document.body.innerHTML = ''
  })

  it('shows all users and timestamps in redemption history for reusable invitation codes', async () => {
    rows = [makeInvitationCode({
      max_uses: 100,
      used_count: 2,
      status: 'active',
      used_by: 42,
      used_at: '2026-12-18T12:30:00Z',
      user: { email: 'latest@example.com' }
    })]
    listRedemptions.mockResolvedValue({
      items: [
        {
          id: 701,
          code: 'INVITE-MULTI-USE',
          notes: '',
          group_name: '',
          user_id: 37,
          user_email: 'first@example.com',
          redeemed_at: '2026-12-17T08:15:00Z',
          type: 'invitation',
          value: 0,
          group_id: null,
          validity_days: 0,
          source: 'invitation'
        },
        {
          id: 702,
          code: 'INVITE-MULTI-USE',
          notes: '',
          group_name: '',
          user_id: 42,
          user_email: 'latest@example.com',
          redeemed_at: '2026-12-18T12:30:00Z',
          type: 'invitation',
          value: 0,
          group_id: null,
          validity_days: 0,
          source: 'invitation'
        }
      ],
      total: 2,
      page: 1,
      page_size: 20,
      pages: 1
    })
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('admin.redeem.columns.lastUsedBy')
    expect(wrapper.text()).toContain('latest@example.com')
    expect(wrapper.text()).toContain('admin.redeem.viewRedemptions')
    await wrapper.get('[data-test="view-redemptions"]').trigger('click')
    await flushPromises()

    expect(listRedemptions).toHaveBeenCalledWith(41, 1, 20)
    expect(wrapper.text()).toContain('first@example.com')
    expect(wrapper.text()).toContain('latest@example.com')
    expect(wrapper.text()).toContain('12/17/2026')
    expect(wrapper.text()).toContain('12/18/2026')
  })

  it('renders the usage state for a used invitation and edits an existing max_uses of 1', async () => {
    rows = [makeInvitationCode({ max_uses: 1, used_count: 1, status: 'used' })]
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('1 / 1')
    expect(wrapper.text()).toContain('admin.redeem.status.used')
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()

    const maxUsesInput = wrapper.get('[data-test="edit-max-uses-input"]')
    expect(maxUsesInput.attributes('disabled')).toBeUndefined()
    await maxUsesInput.setValue('10')
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledWith(41, { max_uses: 10 })
    expect(showSuccess).toHaveBeenCalledWith('admin.redeem.editSuccess')
  })

  it('does not report success for an unchanged invitation', async () => {
    rows = [makeInvitationCode({ max_uses: 10, used_count: 4, status: 'active' })]
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).not.toHaveBeenCalled()
    expect(showInfo).toHaveBeenCalledWith('admin.redeem.noChanges')
    expect(showSuccess).not.toHaveBeenCalledWith('admin.redeem.editSuccess')
  })

  it.each([
    ['payment source', { source: 'payment' }],
    ['admin adjustment source', { source: 'admin_adjustment' }],
    ['admin type', { type: 'admin_balance' }]
  ])('keeps %s records editable only for notes', async (_label, override) => {
    rows = [makeInvitationCode(override)]
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-test="edit-max-uses-input"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="edit-expiry-option"]').exists()).toBe(false)
    await wrapper.get('[data-test="edit-notes-input"]').setValue('reviewed')
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledWith(41, { notes: 'reviewed' })
  })

  it('keeps the configured limit when generation type changes to invitation', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="generate-open"]').trigger('click')
    const maxUsesInput = wrapper.get('[data-test="generate-max-uses-input"]')
    await maxUsesInput.setValue('10')
    await chooseSelectOption(wrapper, 'generate-type-select', 'Invitation')

    expect(maxUsesInput.attributes('disabled')).toBeUndefined()
    expect((maxUsesInput.element as HTMLInputElement).value).toBe('10')
    await wrapper.get('[data-test="generate-form"]').trigger('submit')
    await flushPromises()

    expect(generateRedeemCodes).toHaveBeenCalledWith(1, 'invitation', 0, undefined, undefined, undefined, 10, undefined)
  })

  it('opens custom expiry directly from generation presets and submits its local date', async () => {
    const showPicker = vi.fn()
    Object.defineProperty(HTMLInputElement.prototype, 'showPicker', {
      configurable: true,
      value: showPicker
    })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="generate-open"]').trigger('click')
    await wrapper.get('[data-test="generate-max-uses-input"]').setValue('10')
    await chooseSelectOption(wrapper, 'generate-type-select', 'Invitation')
    await wrapper.get('[data-test="generate-expiry-option-custom"]').trigger('click')
    await flushPromises()

    const customDate = wrapper.get('[data-test="generate-expires-input"]')
    expect(customDate.classes()).toContain('scheme-light')
    expect(customDate.classes()).not.toContain('dark:scheme-dark')
    expect(showPicker).toHaveBeenCalledTimes(1)
    await customDate.setValue('2026-02-08T12:00')
    await wrapper.get('[data-test="generate-form"]').trigger('submit')
    await flushPromises()

    expect(generateRedeemCodes).toHaveBeenCalledWith(
      1,
      'invitation',
      0,
      undefined,
      undefined,
      7,
      10,
      new Date('2026-02-08T12:00').toISOString()
    )
  })

  it('keeps the edited limit when changing an existing code to invitation', async () => {
    rows = [makeInvitationCode({ type: 'balance', value: 10, max_uses: 10 })]
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()
    await chooseSelectOption(wrapper, 'edit-type-select', 'Invitation')

    expect((wrapper.get('[data-test="edit-max-uses-input"]').element as HTMLInputElement).value).toBe('10')
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledWith(41, {
      type: 'invitation',
      value: 0,
      group_id: null
    })
  })

  it('updates an invitation use limit to zero for unlimited use', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="edit-max-uses-input"]').setValue('0')
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledWith(41, { max_uses: 0 })
  })

  it('opens the native picker for custom expiry in the inline control and sends the selected datetime', async () => {
    const showPicker = vi.fn()
    Object.defineProperty(HTMLInputElement.prototype, 'showPicker', {
      configurable: true,
      value: showPicker
    })

    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()
    await chooseSelectOption(wrapper, 'edit-expiry-option', 'Custom')

    const expiryControl = wrapper.get('[data-test="edit-expiry-control"]')
    const expiresInput = expiryControl.get('[data-test="edit-expires-input"]')
    expect(expiresInput.classes()).toContain('scheme-light')
    expect(expiresInput.classes()).not.toContain('dark:scheme-dark')
    expect(expiryControl.find('[data-test="edit-expiry-option"]').exists()).toBe(true)
    expect(showPicker).toHaveBeenCalledTimes(1)
    await expiryControl.get('[data-test="edit-expires-picker"]').trigger('click')
    expect(showPicker).toHaveBeenCalledTimes(2)

    await expiresInput.setValue('2026-02-14T09:35')
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledWith(41, {
      expires_at: new Date('2026-02-14T09:35').toISOString()
    })
  })

  it('falls back to focusing the custom date input when showPicker is unavailable', async () => {
    Reflect.deleteProperty(HTMLInputElement.prototype, 'showPicker')
    const focus = vi.spyOn(HTMLInputElement.prototype, 'focus')
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()
    await chooseSelectOption(wrapper, 'edit-expiry-option', 'Custom')

    expect(focus).toHaveBeenCalled()
  })

  it.each([
    ['1', 1],
    ['3', 3],
    ['7', 7]
  ])('keeps the %s-day expiry preset behavior', async (option, days) => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()
    await chooseSelectOption(wrapper, 'edit-expiry-option', `${days} days`)
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledWith(41, {
      expires_at: new Date(Date.now() + days * 24 * 60 * 60 * 1000).toISOString()
    })
    expect(option).toBe(String(days))
  })

  it('clears expiry with the never-expire preset and preserves an unchanged custom expiry', async () => {
    rows = [makeInvitationCode({ expires_at: '2026-03-15T08:30:00.000Z' })]
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()
    await chooseSelectOption(wrapper, 'edit-expiry-option', 'Never expires')
    await wrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledWith(41, { expires_at: null })

    wrapper.unmount()
    rows = [makeInvitationCode({ expires_at: '2026-03-15T08:30:00.000Z' })]
    const unchangedWrapper = mountView()
    await flushPromises()
    await unchangedWrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()
    expect(unchangedWrapper.get('[data-test="edit-expires-input"]').element).toBeInstanceOf(HTMLInputElement)
    await unchangedWrapper.get('[data-test="redeem-edit-form"]').trigger('submit')
    await flushPromises()

    expect(updateRedeemCode).toHaveBeenCalledTimes(1)
    expect(showInfo).toHaveBeenCalledWith('admin.redeem.noChanges')
  })

  it('uses the inline custom datetime control for batch expiry and includes max_uses zero', async () => {
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-test="select-code"]').setValue(true)
    await wrapper.get('[data-test="batch-update-open"]').trigger('click')
    await flushPromises()

    await wrapper.get('[data-test="batch-field-type"]').setValue(true)
    await chooseSelectOption(wrapper, 'batch-type-select', 'Invitation')
    await wrapper.get('[data-test="batch-field-max-uses"]').setValue(true)
    await wrapper.get('[data-test="batch-max-uses-input"]').setValue('0')
    await wrapper.get('[data-test="batch-field-expires-at"]').setValue(true)
    await chooseSelectOption(wrapper, 'batch-expiry-mode', 'Custom')

    const expiryControl = wrapper.get('[data-test="batch-expiry-control"]')
    const batchExpiresInput = expiryControl.get('[data-test="batch-expires-input"]')
    expect(batchExpiresInput.classes()).toContain('scheme-light')
    expect(batchExpiresInput.classes()).not.toContain('dark:scheme-dark')
    expect(expiryControl.get('[data-test="batch-expiry-mode"]').exists()).toBe(true)
    await batchExpiresInput.setValue('2026-02-20T11:45')
    await wrapper.get('[data-test="batch-update-form"]').trigger('submit')
    await flushPromises()

    expect(batchUpdateRedeemCodes).toHaveBeenCalledWith([41], {
      type: 'invitation',
      value: 0,
      max_uses: 0,
      group_id: null,
      expires_at: new Date('2026-02-20T11:45').toISOString()
    })
  })
})
