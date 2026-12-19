<template>
  <div class="min-w-0 flex-1">
    <button
      ref="triggerRef"
      :data-test="testId"
      type="button"
      :aria-label="ariaLabel || t('admin.redeem.openDatePicker')"
      :aria-haspopup="'dialog'"
      :aria-expanded="isOpen"
      class="flex min-h-10 w-full items-center justify-between gap-2 rounded-lg border border-gray-300 bg-white px-3 py-2 text-left text-sm font-medium text-gray-900 shadow-sm transition-colors hover:border-primary-500 hover:bg-gray-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-100 dark:hover:border-primary-400 dark:hover:bg-dark-700"
      @click="setOpen(true)"
    >
      <span class="min-w-0 truncate">{{ displayValue }}</span>
      <span aria-hidden="true" class="shrink-0 text-primary-600 dark:text-primary-400">▦</span>
    </button>

    <Teleport to="body">
      <div
        v-if="isOpen"
        class="fixed inset-0 z-[70] flex items-end justify-center bg-black/55 p-0 sm:items-center sm:p-4"
        @click.self="cancel"
        @keydown.esc.stop.prevent="cancel"
      >
        <section
          ref="dialogRef"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          tabindex="-1"
          class="max-h-[92dvh] w-full max-w-md overflow-y-auto rounded-t-2xl border border-gray-200 bg-white p-4 pb-[max(1rem,env(safe-area-inset-bottom))] text-gray-900 shadow-2xl sm:rounded-2xl sm:p-5 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-100"
          @keydown="handleDialogKeydown"
        >
          <header class="mb-4 flex items-start justify-between gap-3">
            <div>
              <h2 :id="titleId" class="text-lg font-semibold text-gray-950 dark:text-white">
                {{ t('admin.redeem.dateTimePickerTitle') }}
              </h2>
              <p class="mt-1 text-sm font-medium text-gray-700 dark:text-gray-200" data-test="datetime-picker-selected">
                {{ formattedDraftValue }}
              </p>
            </div>
            <button
              type="button"
              class="rounded-lg px-3 py-2 text-sm font-semibold text-gray-700 hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-gray-200 dark:hover:bg-dark-700"
              :aria-label="t('common.close')"
              @click="cancel"
            >
              ×
            </button>
          </header>

          <div class="rounded-xl border border-gray-200 bg-gray-50 p-3 text-gray-900 dark:border-dark-600 dark:bg-dark-900 dark:text-gray-100">
            <div class="mb-3 flex items-center justify-between gap-2">
              <button
                ref="previousMonthButton"
                type="button"
                class="rounded-lg px-3 py-2 text-base font-bold text-gray-800 hover:bg-gray-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-gray-100 dark:hover:bg-dark-700"
                :aria-label="t('admin.redeem.datePickerPreviousMonth')"
                @click="moveMonth(-1)"
              >
                ‹
              </button>
              <h3 class="text-center text-base font-semibold text-gray-950 dark:text-white" aria-live="polite">
                {{ monthLabel }}
              </h3>
              <button
                type="button"
                class="rounded-lg px-3 py-2 text-base font-bold text-gray-800 hover:bg-gray-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-gray-100 dark:hover:bg-dark-700"
                :aria-label="t('admin.redeem.datePickerNextMonth')"
                @click="moveMonth(1)"
              >
                ›
              </button>
            </div>

            <div role="group" :aria-label="t('admin.redeem.datePickerDate')" class="grid grid-cols-7 gap-1 text-center">
              <span
                v-for="weekday in weekdays"
                :key="weekday"
                role="columnheader"
                class="py-1 text-xs font-bold text-gray-600 dark:text-gray-300"
              >
                {{ weekday }}
              </span>
              <span v-for="(_, index) in calendarDays" :key="`blank-${index}`" aria-hidden="true" class="h-10" />
              <button
                v-for="day in calendarDateButtons"
                :key="day.value"
                type="button"
                :data-calendar-day="day.value"
                :aria-label="day.ariaLabel"
                :aria-pressed="day.value === draftDate"
                :tabindex="day.value === draftDate ? 0 : -1"
                :class="[
                  'h-10 rounded-lg text-sm font-semibold transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500',
                  day.value === draftDate
                    ? 'bg-primary-700 text-white dark:bg-primary-400 dark:text-gray-950'
                    : 'text-gray-800 hover:bg-gray-200 dark:text-gray-100 dark:hover:bg-dark-700'
                ]"
                @click="draftDate = day.value"
                @keydown="handleDateKeydown($event, day.value)"
              >
                {{ day.dayNumber }}
              </button>
            </div>
          </div>

          <div class="mt-4">
            <p class="mb-2 block text-sm font-semibold text-gray-800 dark:text-gray-100">
              {{ t('admin.redeem.datePickerTime') }}
            </p>
            <div class="grid grid-cols-2 gap-3">
              <label class="block text-xs font-semibold text-gray-700 dark:text-gray-200">
                {{ t('admin.redeem.datePickerHour') }}
                <input
                  v-model="draftHour"
                  inputmode="numeric"
                  maxlength="2"
                  pattern="[0-9]{1,2}"
                  class="mt-1 min-h-11 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-base font-semibold text-gray-950 shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500/30 dark:border-dark-500 dark:bg-dark-900 dark:text-white"
                  :aria-label="t('admin.redeem.datePickerHour')"
                  data-test="datetime-picker-hour"
                  @blur="normalizeTimePart('hour')"
                />
              </label>
              <label class="block text-xs font-semibold text-gray-700 dark:text-gray-200">
                {{ t('admin.redeem.datePickerMinute') }}
                <input
                  v-model="draftMinute"
                  inputmode="numeric"
                  maxlength="2"
                  pattern="[0-9]{1,2}"
                  class="mt-1 min-h-11 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-base font-semibold text-gray-950 shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500/30 dark:border-dark-500 dark:bg-dark-900 dark:text-white"
                  :aria-label="t('admin.redeem.datePickerMinute')"
                  data-test="datetime-picker-minute"
                  @blur="normalizeTimePart('minute')"
                />
              </label>
            </div>
            <p v-if="validationMessage" class="mt-2 text-sm font-medium text-red-700 dark:text-red-300" role="alert">
              {{ validationMessage }}
            </p>
          </div>

          <footer class="mt-5 flex justify-end gap-3">
            <button
              type="button"
              class="min-h-11 rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-semibold text-gray-800 hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:border-dark-500 dark:bg-dark-800 dark:text-gray-100 dark:hover:bg-dark-700"
              data-test="datetime-picker-cancel"
              @click="cancel"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              class="min-h-11 rounded-lg bg-primary-700 px-4 py-2 text-sm font-semibold text-white hover:bg-primary-800 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 dark:bg-primary-400 dark:text-gray-950 dark:hover:bg-primary-300 dark:focus-visible:ring-offset-dark-800"
              data-test="datetime-picker-confirm"
              @click="confirm"
            >
              {{ t('common.confirm') }}
            </button>
          </footer>
        </section>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{
  modelValue: string
  open?: boolean
  ariaLabel?: string
  testId?: string
}>(), {
  open: false,
  ariaLabel: '',
  testId: undefined
})

const emit = defineEmits<{
  (event: 'update:modelValue', value: string): void
  (event: 'update:open', value: boolean): void
}>()

const { t, locale } = useI18n()
const titleId = `date-time-picker-title-${Math.random().toString(36).slice(2, 10)}`
const dialogRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLButtonElement | null>(null)
const previouslyFocused = ref<HTMLElement | null>(null)
const previousMonthButton = ref<HTMLButtonElement | null>(null)
const isOpen = ref(false)
const draftDate = ref('')
const draftHour = ref('00')
const draftMinute = ref('00')
const validationMessage = ref('')
const monthCursor = ref(new Date())
let restoreFocusOnClose = true

const pad = (value: number) => String(value).padStart(2, '0')
const formatDate = (date: Date) => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
const parseLocalValue = (value: string) => {
  const match = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(value)
  if (!match) return null
  const [, yearText, monthText, dayText, hourText, minuteText] = match
  const date = new Date(0)
  date.setFullYear(Number(yearText), Number(monthText) - 1, Number(dayText))
  date.setHours(Number(hourText), Number(minuteText), 0, 0)
  if (
    date.getFullYear() !== Number(yearText) ||
    date.getMonth() !== Number(monthText) - 1 ||
    date.getDate() !== Number(dayText) ||
    Number(hourText) > 23 || Number(minuteText) > 59
  ) return null
  return date
}
const toLocalValue = () => `${draftDate.value}T${draftHour.value}:${draftMinute.value}`
const fallbackDate = () => {
  const date = new Date()
  date.setDate(date.getDate() + 1)
  date.setHours(23, 59, 0, 0)
  return date
}

const displayValue = computed(() => {
  const date = parseLocalValue(props.modelValue)
  return date ? `${formatDate(date)} ${pad(date.getHours())}:${pad(date.getMinutes())}` : t('admin.redeem.datePickerChoose')
})
const formattedDraftValue = computed(() => {
  const date = parseLocalValue(toLocalValue())
  if (!date) return ''
  return new Intl.DateTimeFormat(locale?.value || undefined, {
    year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit', hourCycle: 'h23'
  }).format(date)
})
const monthLabel = computed(() => new Intl.DateTimeFormat(locale?.value || undefined, {
  year: 'numeric', month: 'long'
}).format(monthCursor.value))
const weekdays = computed(() => {
  const base = new Date(2024, 0, 7)
  return Array.from({ length: 7 }, (_, index) => {
    const day = new Date(base)
    day.setDate(base.getDate() + index)
    return new Intl.DateTimeFormat(locale?.value || undefined, { weekday: 'short' }).format(day)
  })
})
const calendarDays = computed(() => {
  const firstDay = new Date(monthCursor.value.getFullYear(), monthCursor.value.getMonth(), 1).getDay()
  return Array.from({ length: firstDay }, (_, index) => index)
})
const calendarDateButtons = computed(() => {
  const year = monthCursor.value.getFullYear()
  const month = monthCursor.value.getMonth()
  const count = new Date(year, month + 1, 0).getDate()
  return Array.from({ length: count }, (_, index) => {
    const dayNumber = index + 1
    const dayDate = new Date(year, month, dayNumber)
    return {
      dayNumber,
      value: formatDate(dayDate),
      ariaLabel: new Intl.DateTimeFormat(locale?.value || undefined, {
        year: 'numeric', month: 'long', day: 'numeric'
      }).format(dayDate)
    }
  })
})

const setOpen = (open: boolean) => {
  if (isOpen.value === open) return
  if (open) {
    restoreFocusOnClose = true
    previouslyFocused.value = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const current = parseLocalValue(props.modelValue) || fallbackDate()
    draftDate.value = formatDate(current)
    draftHour.value = pad(current.getHours())
    draftMinute.value = pad(current.getMinutes())
    monthCursor.value = new Date(current.getFullYear(), current.getMonth(), 1)
    validationMessage.value = ''
  }
  isOpen.value = open
  emit('update:open', open)
  if (open) {
    void nextTick(() => {
      dialogRef.value?.focus()
      previousMonthButton.value?.focus()
    })
  } else {
    void nextTick(() => {
      if (restoreFocusOnClose) (previouslyFocused.value || triggerRef.value)?.focus()
    })
  }
}

const moveMonth = (delta: number) => {
  monthCursor.value = new Date(monthCursor.value.getFullYear(), monthCursor.value.getMonth() + delta, 1)
}
const handleDateKeydown = (event: KeyboardEvent, value: string) => {
  const offsetBy = (days: number) => {
    const date = parseLocalValue(`${value}T00:00`)
    if (!date) return
    date.setDate(date.getDate() + days)
    const next = formatDate(date)
    draftDate.value = next
    monthCursor.value = new Date(date.getFullYear(), date.getMonth(), 1)
    void nextTick(() => dialogRef.value?.querySelector<HTMLButtonElement>(`[data-calendar-day="${next}"]`)?.focus())
  }
  switch (event.key) {
    case 'ArrowLeft': event.preventDefault(); offsetBy(-1); break
    case 'ArrowRight': event.preventDefault(); offsetBy(1); break
    case 'ArrowUp': event.preventDefault(); offsetBy(-7); break
    case 'ArrowDown': event.preventDefault(); offsetBy(7); break
    case 'Home': event.preventDefault(); offsetBy(-((parseLocalValue(`${value}T00:00`)?.getDay() ?? 0))); break
    case 'End': event.preventDefault(); offsetBy(6 - (parseLocalValue(`${value}T00:00`)?.getDay() ?? 0)); break
  }
}
const normalizeTimePart = (part: 'hour' | 'minute') => {
  const target = part === 'hour' ? draftHour : draftMinute
  const max = part === 'hour' ? 23 : 59
  const digits = target.value.replace(/\D/g, '').slice(0, 2)
  const parsed = digits === '' ? 0 : Number(digits)
  target.value = pad(Math.max(0, Math.min(max, parsed)))
  validationMessage.value = ''
}
const handleDialogKeydown = (event: KeyboardEvent) => {
  if (event.key !== 'Tab' || !dialogRef.value) return
  const focusable = Array.from(dialogRef.value.querySelectorAll<HTMLElement>(
    'button:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])'
  ))
  if (!focusable.length) return
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}
const confirm = () => {
  normalizeTimePart('hour')
  normalizeTimePart('minute')
  const date = parseLocalValue(toLocalValue())
  if (!date || date.getTime() <= Date.now()) {
    validationMessage.value = t('admin.redeem.expiryDateRequired')
    return
  }
  emit('update:modelValue', toLocalValue())
  setOpen(false)
}
const cancel = () => setOpen(false)

onMounted(() => {
  if (props.open) setOpen(true)
})
watch(() => props.open, (open) => {
  if (open && !isOpen.value) setOpen(true)
  else if (!open && isOpen.value) setOpen(false)
})
watch(() => isOpen.value, (open) => {
  if (open) document.addEventListener('keydown', onGlobalEscape)
  else document.removeEventListener('keydown', onGlobalEscape)
})
const onGlobalEscape = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && isOpen.value) {
    event.stopPropagation()
    cancel()
  }
}
onBeforeUnmount(() => document.removeEventListener('keydown', onGlobalEscape))
</script>
