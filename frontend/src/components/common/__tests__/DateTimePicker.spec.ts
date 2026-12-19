import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'

import DateTimePicker from '../DateTimePicker.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => ({
      'admin.redeem.dateTimePickerTitle': 'Choose date and time',
      'admin.redeem.datePickerChoose': 'Choose date and time',
      'admin.redeem.datePickerDate': 'Date',
      'admin.redeem.datePickerTime': 'Time',
      'admin.redeem.datePickerHour': 'Hour',
      'admin.redeem.datePickerMinute': 'Minute',
      'admin.redeem.datePickerPreviousMonth': 'Previous month',
      'admin.redeem.datePickerNextMonth': 'Next month',
      'admin.redeem.openDatePicker': 'Open date and time picker',
      'admin.redeem.expiryDateRequired': 'Choose a future date and time',
      'common.close': 'Close',
      'common.cancel': 'Cancel',
      'common.confirm': 'Confirm'
    }[key] ?? key),
    locale: ref('en')
  })
}))

const mountPicker = (modelValue = '2024-01-15T08:10') => mount(DateTimePicker, {
  props: { modelValue, testId: 'date-time-trigger' },
  attachTo: document.body,
  global: { stubs: { Teleport: true } }
})

describe('DateTimePicker', () => {
  it('selects a future calendar day and time, and emits the local datetime only on confirm', async () => {
    const seed = new Date(Date.now())
    seed.setDate(seed.getDate() + 10)
    const localDate = `${seed.getFullYear()}-${String(seed.getMonth() + 1).padStart(2, '0')}-${String(seed.getDate()).padStart(2, '0')}`
    const wrapper = mountPicker(`${localDate}T08:10`)
    await wrapper.get('[data-test="date-time-trigger"]').trigger('click')
    await wrapper.get('[aria-label="Next month"]').trigger('click')
    const selectedDate = new Date(seed.getFullYear(), seed.getMonth() + 1, 15)
    const selectedDateKey = `${selectedDate.getFullYear()}-${String(selectedDate.getMonth() + 1).padStart(2, '0')}-${String(selectedDate.getDate()).padStart(2, '0')}`

    await wrapper.get(`[data-calendar-day="${selectedDateKey}"]`).trigger('click')
    await wrapper.get('[data-test="datetime-picker-hour"]').setValue('16')
    await wrapper.get('[data-test="datetime-picker-minute"]').setValue('45')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()

    await wrapper.get('[data-test="datetime-picker-confirm"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')).toEqual([[`${selectedDateKey}T16:45`]])
    expect(wrapper.emitted('update:open')).toEqual([[true], [false]])
  })

  it('closes without emitting the draft value when cancelled', async () => {
    const wrapper = mountPicker()
    await wrapper.get('[data-test="date-time-trigger"]').trigger('click')
    await wrapper.get('[data-calendar-day="2024-01-20"]').trigger('click')
    await wrapper.get('[data-test="datetime-picker-hour"]').setValue('20')
    await wrapper.get('[data-test="datetime-picker-cancel"]').trigger('click')

    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    expect(wrapper.emitted('update:open')).toEqual([[true], [false]])
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('has readable light and dark dialog surfaces and a visible selected datetime', async () => {
    const wrapper = mountPicker()
    await wrapper.get('[data-test="date-time-trigger"]').trigger('click')
    const dialog = wrapper.get('[role="dialog"]')

    expect(dialog.classes()).toContain('bg-white')
    expect(dialog.classes()).toContain('text-gray-900')
    expect(dialog.classes()).toContain('dark:bg-dark-800')
    expect(dialog.classes()).toContain('dark:text-gray-100')
    expect(wrapper.text()).toContain('Choose date and time')
    expect(wrapper.text()).toContain('Hour')
    expect(wrapper.text()).toContain('Minute')
    expect(wrapper.get('[data-test="datetime-picker-selected"]').text()).toContain('January 15, 2024')
    expect(wrapper.get('[data-test="date-time-trigger"]').text()).toContain('2024-01-15 08:10')
    expect(wrapper.find('input[type="datetime-local"]').exists()).toBe(false)
  })
})
