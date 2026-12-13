import { nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it } from 'vitest'
import ThemePicker from '../ThemePicker.vue'
import { applySiteTheme, DEFAULT_SITE_THEME, setThemePreset } from '@/composables/useSiteTheme'

describe('ThemePicker', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    localStorage.clear()
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 1024 })
    Object.defineProperty(window, 'innerHeight', { configurable: true, value: 768 })
    setThemePreset(null)
    applySiteTheme(DEFAULT_SITE_THEME, { colorMode: true })
  })

  it('opens by keyboard, saves selections, restores defaults and returns Escape focus', async () => {
    const wrapper = mount(ThemePicker, {
      attachTo: document.body,
      global: { plugins: [createI18n({ legacy: false, locale: 'zh' })] },
    })
    const trigger = wrapper.get('button')
    await trigger.trigger('click')

    const orange = document.body.querySelector<HTMLInputElement>('input[value="orange"]')!
    orange.checked = true
    orange.dispatchEvent(new Event('change', { bubbles: true }))
    await nextTick()
    expect(localStorage.getItem('site-theme-preset')).toBe('orange')

    const dark = document.body.querySelectorAll<HTMLInputElement>('input[name="customer-mode"]')[2]
    dark.checked = true
    dark.dispatchEvent(new Event('change', { bubbles: true }))
    await nextTick()
    expect(localStorage.getItem('theme')).toBe('dark')

    const siteDefaultMode = document.body.querySelectorAll<HTMLInputElement>('input[name="customer-mode"]')[0]
    siteDefaultMode.checked = true
    siteDefaultMode.dispatchEvent(new Event('change', { bubbles: true }))
    await nextTick()
    expect(localStorage.getItem('theme')).toBeNull()

    const siteDefaultPreset = document.body.querySelector<HTMLInputElement>('input[name="customer-preset"]')!
    siteDefaultPreset.checked = true
    siteDefaultPreset.dispatchEvent(new Event('change', { bubbles: true }))
    await nextTick()
    expect(localStorage.getItem('site-theme-preset')).toBeNull()

    await wrapper.trigger('keydown', { key: 'Escape' })
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
    wrapper.unmount()
  })

  it('keeps the popup fully inside a narrow viewport instead of anchoring it off-screen', async () => {
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 360 })
    Object.defineProperty(window, 'innerHeight', { configurable: true, value: 760 })
    const wrapper = mount(ThemePicker, {
      attachTo: document.body,
      global: { plugins: [createI18n({ legacy: false, locale: 'zh' })] },
    })
    const trigger = wrapper.get('button')
    trigger.element.getBoundingClientRect = () => new DOMRect(202, 120, 42, 44)
    await trigger.trigger('click')

    const popup = document.body.querySelector<HTMLElement>('#customer-theme-picker')!
    popup.getBoundingClientRect = () => new DOMRect(0, 0, 288, 440)
    window.dispatchEvent(new Event('resize'))
    await new Promise((resolve) => requestAnimationFrame(() => resolve(undefined)))

    expect(popup.style.position).toBe('fixed')
    expect(popup.style.left).toBe('8px')
    expect(popup.style.width).toBe('288px')
    expect(Number.parseFloat(popup.style.left)).toBeGreaterThanOrEqual(0)
    expect(Number.parseFloat(popup.style.left) + Number.parseFloat(popup.style.width)).toBeLessThanOrEqual(360)
    expect(popup.style.visibility).toBe('visible')
    wrapper.unmount()
  })

  it('flips above the trigger when the remaining viewport height is too small', async () => {
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 360 })
    Object.defineProperty(window, 'innerHeight', { configurable: true, value: 420 })
    const wrapper = mount(ThemePicker, {
      attachTo: document.body,
      global: { plugins: [createI18n({ legacy: false, locale: 'zh' })] },
    })
    const trigger = wrapper.get('button')
    trigger.element.getBoundingClientRect = () => new DOMRect(202, 360, 42, 44)
    await trigger.trigger('click')

    const popup = document.body.querySelector<HTMLElement>('#customer-theme-picker')!
    popup.getBoundingClientRect = () => new DOMRect(0, 0, 288, 360)
    window.dispatchEvent(new Event('resize'))
    await new Promise((resolve) => requestAnimationFrame(() => resolve(undefined)))

    expect(Number.parseFloat(popup.style.top)).toBe(8)
    expect(Number.parseFloat(popup.style.top) + Number.parseFloat(popup.style.maxHeight)).toBeLessThanOrEqual(420)
    wrapper.unmount()
  })
})
