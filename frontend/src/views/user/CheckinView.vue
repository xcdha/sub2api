<template>
  <AppLayout>
    <div class="mx-auto max-w-5xl space-y-6">
    <header class="space-y-2">
      <h1 class="text-2xl font-bold text-gray-900 dark:text-white">每日签到</h1>
      <p class="text-sm text-gray-500 dark:text-dark-400">
        每天签到领取余额奖励，连续签到逐日提高奖励，5 天为一轮。
      </p>
    </header>

    <div
      v-if="status && !status.enabled"
      class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-200"
      role="status"
      data-testid="checkin-disabled-notice"
    >
      每日签到暂未开放，当前无法领取签到奖励。
    </div>

    <section class="card overflow-hidden">
      <div
        class="grid gap-6 bg-gradient-to-br from-primary-600 to-primary-700 px-6 py-7 text-white
               sm:grid-cols-[1fr_auto] sm:items-center sm:px-8"
      >
        <div>
          <p class="text-sm font-medium text-primary-100">
            今日签到 · {{ status?.date || '—' }}
          </p>
          <p class="mt-2 text-sm text-primary-100">
            {{ status?.checked_in ? '今日已领取' : '今日奖励' }}
          </p>
          <p class="mt-1 text-4xl font-bold">{{ money(todayReward) }}</p>
          <p class="mt-3 text-sm text-primary-100">
            签到日期按北京时间每日 00:00 切换，不支持补签。
          </p>
        </div>
        <button
          type="button"
          class="inline-flex min-h-12 items-center justify-center rounded-xl bg-white px-6 py-3
                 text-sm font-semibold text-primary-700 shadow-sm transition hover:bg-primary-50
                 disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="!status?.enabled || status?.checked_in || submitting || loading"
          @click="handleCheckin"
        >
          <span v-if="submitting">签到中…</span>
          <span v-else-if="status?.checked_in">今日已签到</span>
          <span v-else-if="status?.enabled">立即签到</span>
          <span v-else>签到未开启</span>
        </button>
      </div>
      <div
        class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 px-6 py-4
               dark:border-dark-800 sm:px-8"
      >
        <p class="text-sm text-gray-600 dark:text-dark-300">
          当前连续签到 {{ status?.consecutive_days || 0 }} 天
        </p>
        <p class="text-sm text-gray-500 dark:text-dark-400">
          当前余额:
          <strong class="text-gray-800 dark:text-white">{{ money(status?.balance || 0) }}</strong>
        </p>
      </div>
    </section>

    <section class="card p-5 sm:p-6">
      <div class="mb-5 flex flex-wrap items-end justify-between gap-2">
        <div>
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">五日连续签到进度</h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            第 {{ status?.streak_day || 1 }} 天
          </p>
        </div>
        <span class="text-sm text-gray-500 dark:text-dark-400">
          当前连续签到 {{ status?.consecutive_days || 0 }} 天
        </span>
      </div>
      <div class="grid grid-cols-5 gap-2 sm:gap-3">
        <div
          v-for="day in 5"
          :key="day"
          class="rounded-xl border p-3 text-center transition-colors sm:p-4"
          :class="dayClass(day)"
        >
          <div class="text-xs opacity-80">第 {{ day }} 天</div>
          <div class="mt-2 text-sm font-bold sm:text-base">{{ money(rewardOf(day)) }}</div>
          <div class="mt-1 text-[11px] opacity-80">{{ dayLabel(day) }}</div>
        </div>
      </div>
    </section>

    <div class="grid gap-6 lg:grid-cols-[1.2fr_0.8fr]">
      <section class="card p-5 sm:p-6">
        <div class="mb-5 flex items-center justify-between gap-3">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">本月签到日历</h2>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="btn btn-secondary px-3 py-2"
              aria-label="上个月"
              @click="shiftMonth(-1)"
            >
              ‹
            </button>
            <span class="min-w-28 text-center text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ monthLabel }}
            </span>
            <button
              type="button"
              class="btn btn-secondary px-3 py-2"
              aria-label="下个月"
              :disabled="!canGoNext"
              @click="shiftMonth(1)"
            >
              ›
            </button>
          </div>
        </div>
        <div class="grid grid-cols-7 gap-1 text-center">
          <div
            v-for="w in weekdays"
            :key="w"
            class="py-2 text-xs font-medium text-gray-500 dark:text-dark-400"
          >
            {{ w }}
          </div>
          <div
            v-for="(cell, idx) in calendarCells"
            :key="idx"
            class="flex aspect-square flex-col items-center justify-center rounded-lg text-sm"
            :class="cellClass(cell)"
          >
            <template v-if="cell">
              <span>{{ cell.day }}</span>
              <span v-if="cell.checked" class="mt-0.5 text-[10px] font-bold">✓</span>
            </template>
          </div>
        </div>
      </section>

      <section class="card p-5 sm:p-6">
        <h2 class="mb-4 text-lg font-semibold text-gray-900 dark:text-white">签到历史</h2>
        <div v-if="!history.length" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">
          暂无签到记录
        </div>
        <div v-else class="divide-y divide-gray-100 dark:divide-dark-800">
          <div
            v-for="item in history"
            :key="item.date + '-' + item.streak_day"
            class="flex items-center justify-between gap-3 py-3 first:pt-0"
          >
            <div>
              <p class="text-sm font-medium text-gray-800 dark:text-dark-100">{{ item.date }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                第 {{ item.streak_day }} 天
              </p>
            </div>
            <span class="text-sm font-semibold text-emerald-700 dark:text-emerald-300">
              +{{ money(item.reward) }}
            </span>
          </div>
        </div>
      </section>
    </div>
  </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  getCheckinHistory,
  getCheckinStatus,
  postCheckin,
  type CheckinHistoryItem,
  type CheckinStatus
} from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()

const status = ref<CheckinStatus | null>(null)
const history = ref<CheckinHistoryItem[]>([])
const loading = ref(false)
const submitting = ref(false)
const currentMonth = ref('')

const weekdays = ['日', '一', '二', '三', '四', '五', '六']

const todayReward = computed(() => {
  if (!status.value) return 0
  return status.value.checked_in ? status.value.reward : status.value.next_reward
})

const monthLabel = computed(() => {
  const m = currentMonth.value || status.value?.month || ''
  if (!m) return ''
  const [y, mo] = m.split('-')
  return `${y}年${Number(mo)}月`
})

const canGoNext = computed(() => {
  const now = new Date()
  const cur = currentMonth.value || status.value?.month || ''
  const thisMonth = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
  return cur < thisMonth
})

interface CalendarCell {
  day: number
  checked: boolean
  today: boolean
}

const calendarCells = computed<(CalendarCell | null)[]>(() => {
  const m = currentMonth.value || status.value?.month || ''
  if (!m) return []
  const [y, mo] = m.split('-').map(Number)
  const firstWeekday = new Date(Date.UTC(y, mo - 1, 1)).getUTCDay()
  const daysInMonth = new Date(Date.UTC(y, mo, 0)).getUTCDate()
  const checkedSet = new Set((status.value?.calendar || []).map((c) => c.date))
  const todayStr = status.value?.date || ''
  const cells: (CalendarCell | null)[] = []
  for (let i = 0; i < firstWeekday; i += 1) cells.push(null)
  for (let d = 1; d <= daysInMonth; d += 1) {
    const key = `${m}-${String(d).padStart(2, '0')}`
    cells.push({ day: d, checked: checkedSet.has(key), today: key === todayStr })
  }
  while (cells.length % 7 !== 0) cells.push(null)
  return cells
})

function money(v: number | undefined | null): string {
  return '¥' + Number(v || 0).toFixed(2)
}

function rewardOf(day: number): number {
  const list = status.value?.rewards || []
  return list[day - 1] ?? 0
}

function dayClass(day: number): string {
  const progress = status.value?.progress_count ?? 0
  const streakDay = status.value?.streak_day ?? 1
  if (day <= progress) {
    return 'border-emerald-300 bg-emerald-50 text-emerald-800 dark:border-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-200'
  }
  if (day === streakDay) {
    return 'border-primary-300 bg-primary-50 text-primary-800 dark:border-primary-700 dark:bg-primary-900/20 dark:text-primary-200'
  }
  return 'border-gray-200 bg-gray-50 text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400'
}

function dayLabel(day: number): string {
  const progress = status.value?.progress_count ?? 0
  const streakDay = status.value?.streak_day ?? 1
  if (day <= progress) return '已完成'
  if (day === streakDay) return status.value?.checked_in ? '已完成' : '今日'
  return '—'
}

function cellClass(cell: CalendarCell | null): string {
  if (!cell) return ''
  if (cell.checked) {
    return 'bg-emerald-100 font-semibold text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-200'
  }
  if (cell.today) return 'ring-1 ring-primary-500 text-primary-700 dark:text-primary-300'
  return 'text-gray-700 dark:text-dark-200'
}

async function load(month?: string) {
  loading.value = true
  try {
    const data = await getCheckinStatus(month)
    status.value = data
    currentMonth.value = data.month
  } catch (err) {
    console.error('Failed to load check-in status:', err)
    appStore.showError('签到状态加载失败')
  } finally {
    loading.value = false
  }
}

async function loadHistory() {
  try {
    const data = await getCheckinHistory(1, 20)
    history.value = data.items
  } catch (err) {
    console.error('Failed to load check-in history:', err)
  }
}

async function handleCheckin() {
  if (submitting.value) return
  submitting.value = true
  try {
    const result = await postCheckin()
    appStore.showSuccess(`签到成功，${money(result.reward)}`)
    await load(currentMonth.value)
    await loadHistory()
  } catch (err) {
    console.error('Daily check-in failed:', err)
    appStore.showError('签到失败，请稍后重试')
  } finally {
    submitting.value = false
  }
}

function shiftMonth(delta: number) {
  const base = currentMonth.value || status.value?.month || ''
  if (!base) return
  const [y, mo] = base.split('-').map(Number)
  const d = new Date(Date.UTC(y, mo - 1 + delta, 1))
  const next = `${d.getUTCFullYear()}-${String(d.getUTCMonth() + 1).padStart(2, '0')}`
  void load(next)
}

onMounted(() => {
  void load()
  void loadHistory()
})
</script>
