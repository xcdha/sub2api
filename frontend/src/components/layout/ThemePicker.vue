<template>
  <div ref="root" class="shrink-0" @keydown.esc="closeAndFocus">
    <button
      ref="trigger"
      type="button"
      class="btn-ghost btn-icon"
      :aria-label="label"
      :title="label"
      :aria-expanded="open"
      aria-controls="customer-theme-picker"
      @click="toggle"
    >
      <Icon name="sun" size="md" />
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        id="customer-theme-picker"
        ref="panel"
        class="fixed z-50 overflow-y-auto rounded-xl border border-gray-200 bg-white p-4 shadow-xl dark:border-dark-700 dark:bg-dark-900"
        :style="panelStyle"
        @keydown.esc="closeAndFocus"
      >
        <fieldset>
          <legend class="mb-3 font-semibold">{{ label }}</legend>
          <label class="mb-3 flex cursor-pointer items-center gap-2 text-sm">
            <input type="radio" name="customer-preset" :checked="preset === null" @change="setPreset(null)">
            {{ zh ? '跟随站点主题' : 'Site default' }}
          </label>
          <div class="grid grid-cols-2 gap-2">
            <label v-for="item in THEME_PRESETS" :key="item.id" class="flex min-h-11 cursor-pointer items-center gap-2 rounded-lg border border-gray-200 p-2 text-sm dark:border-dark-700" :style="{ borderColor: preset === item.id ? swatch(item) : undefined }">
              <input type="radio" name="customer-preset" :value="item.id" :checked="preset === item.id" @change="setPreset(item.id)">
              <span class="h-3 w-3 shrink-0 rounded-full" :style="{ background: swatch(item) }" aria-hidden="true" />
              {{ zh ? item.zh : item.en }}
            </label>
          </div>
        </fieldset>
        <fieldset class="mt-4 border-t border-gray-200 pt-3 dark:border-dark-700">
          <legend class="px-1 text-sm">{{ zh ? '明暗模式' : 'Color mode' }}</legend>
          <div class="flex flex-wrap gap-3">
            <label class="flex min-h-10 cursor-pointer items-center gap-1 text-sm">
              <input type="radio" name="customer-mode" :checked="override === null" @change="setPreference(null)">
              {{ zh ? '站点默认' : 'Site default' }}
            </label>
            <label v-for="mode in modes" :key="mode.id" class="flex min-h-10 cursor-pointer items-center gap-1 text-sm">
              <input type="radio" name="customer-mode" :checked="override === mode.id" @change="setPreference(mode.id)">
              {{ zh ? mode.zh : mode.en }}
            </label>
          </div>
        </fieldset>
        <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">{{ zh ? '仅保存在当前浏览器。可随时恢复站点主题。' : 'Saved in this browser. Restore the site theme at any time.' }}</p>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, type CSSProperties } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { THEME_PRESETS, useSiteColorMode, useSiteTheme } from '@/composables/useSiteTheme'
import { paletteHex } from '@/theme/palettes'

const { locale } = useI18n()
const zh = computed(() => locale.value.startsWith('zh'))
const label = computed(() => zh.value ? '外观与主题' : 'Appearance and themes')
const { preset, setPreset } = useSiteTheme()
const { override, setPreference } = useSiteColorMode()
const open = ref(false)
const positioned = ref(false)
const root = ref<HTMLElement | null>(null)
const trigger = ref<HTMLButtonElement | null>(null)
const panel = ref<HTMLDivElement | null>(null)
const position = ref({ left: 8, top: 8, width: 288, maxHeight: 560 })
const panelStyle = computed<CSSProperties>(() => ({
  position: 'fixed',
  left: `${position.value.left}px`,
  top: `${position.value.top}px`,
  width: `${position.value.width}px`,
  maxHeight: `${position.value.maxHeight}px`,
  visibility: positioned.value ? 'visible' : 'hidden',
}))
const modes = [
  { id: 'light', zh: '浅色', en: 'Light' },
  { id: 'dark', zh: '深色', en: 'Dark' },
  { id: 'system', zh: '系统', en: 'System' },
] as const
const swatch = (item: typeof THEME_PRESETS[number]) => paletteHex(item.primary === 'black' ? 'neutral' : item.primary, 600)

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), Math.max(min, max))
}

async function updatePanelPosition(): Promise<void> {
  const anchor = trigger.value?.getBoundingClientRect()
  const menu = panel.value
  if (!anchor || !menu) return

  const viewportWidth = document.documentElement.clientWidth || window.innerWidth
  const viewportHeight = window.innerHeight
  const margin = 8
  const width = Math.max(0, Math.min(288, viewportWidth - margin * 2))
  const maxHeight = Math.max(0, viewportHeight - margin * 2)
  const left = clamp(anchor.right - width, margin, viewportWidth - width - margin)

  // Measure after width/max-height reflow so the popup can flip above the
  // trigger when the phone's visible screen has insufficient space below.
  position.value = { left, top: margin, width, maxHeight }
  await nextTick()
  const menuHeight = menu.getBoundingClientRect().height
  const below = anchor.bottom + margin
  const top = below + menuHeight <= viewportHeight - margin
    ? below
    : clamp(anchor.top - menuHeight - margin, margin, viewportHeight - menuHeight - margin)
  position.value = { left, top, width, maxHeight }
  positioned.value = true
}

let frame = 0
function schedulePositionUpdate(): void {
  if (!open.value) return
  if (frame) window.cancelAnimationFrame(frame)
  frame = window.requestAnimationFrame(() => {
    frame = 0
    void updatePanelPosition()
  })
}

async function toggle(): Promise<void> {
  open.value = !open.value
  positioned.value = false
  if (!open.value) return
  await nextTick()
  await updatePanelPosition()
  panel.value?.querySelector<HTMLInputElement>('input:checked')?.focus()
}

function closeAndFocus(): void {
  open.value = false
  positioned.value = false
  trigger.value?.focus()
}

function outside(event: PointerEvent): void {
  const target = event.target
  if (target instanceof Node && !root.value?.contains(target) && !panel.value?.contains(target)) {
    open.value = false
    positioned.value = false
  }
}

onMounted(() => {
  document.addEventListener('pointerdown', outside)
  window.addEventListener('resize', schedulePositionUpdate)
  window.addEventListener('scroll', schedulePositionUpdate, true)
  window.visualViewport?.addEventListener('resize', schedulePositionUpdate)
  window.visualViewport?.addEventListener('scroll', schedulePositionUpdate)
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', outside)
  window.removeEventListener('resize', schedulePositionUpdate)
  window.removeEventListener('scroll', schedulePositionUpdate, true)
  window.visualViewport?.removeEventListener('resize', schedulePositionUpdate)
  window.visualViewport?.removeEventListener('scroll', schedulePositionUpdate)
  if (frame) window.cancelAnimationFrame(frame)
})
</script>
