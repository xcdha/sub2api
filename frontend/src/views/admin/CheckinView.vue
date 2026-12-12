<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6">
    <header class="space-y-2">
      <h1 class="text-2xl font-bold text-gray-900 dark:text-white">每日签到管理</h1>
      <p class="text-sm text-gray-500 dark:text-dark-400">
        配置签到开关与 5 天阶梯奖励，查看签到统计与记录。
      </p>
    </header>

    <section class="card p-5 sm:p-6">
      <form class="space-y-6" @submit.prevent="handleSave">
        <label class="flex cursor-pointer items-center gap-3">
          <input
            v-model="enabled"
            type="checkbox"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            :disabled="saving || loading"
          />
          <span class="font-medium text-gray-900 dark:text-white">启用每日签到</span>
        </label>

        <div>
          <h2 class="mb-3 text-base font-semibold text-gray-900 dark:text-white">5 天阶梯奖励</h2>
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
            <label v-for="(_, idx) in rewards" :key="idx" class="block">
              <span class="mb-1 block text-sm text-gray-600 dark:text-dark-300">
                第 {{ idx + 1 }} 天
              </span>
              <input
                v-model.number="rewards[idx]"
                type="number"
                min="0.00000001"
                max="1000000"
                step="0.01"
                class="input"
                :disabled="saving || loading"
              />
            </label>
          </div>
        </div>

        <div class="flex justify-end">
          <button type="submit" class="btn btn-primary" :disabled="saving || loading">
            {{ saving ? '保存中…' : '保存配置' }}
          </button>
        </div>
      </form>
    </section>

    <section class="space-y-3">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">签到统计</h2>
      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div v-for="card in statCards" :key="card.label" class="card p-5">
          <p class="text-sm text-gray-500 dark:text-dark-400">{{ card.label }}</p>
          <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">{{ card.value }}</p>
        </div>
      </div>
    </section>

    <section class="card overflow-hidden">
      <div
        class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 p-5
               dark:border-dark-800"
      >
        <h2 class="text-lg font-semibold text-gray-900 dark:text-white">签到记录</h2>
        <button type="button" class="btn btn-secondary" :disabled="loading" @click="reload">
          刷新
        </button>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-100 dark:divide-dark-800">
          <thead class="bg-gray-50 dark:bg-dark-900">
            <tr>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
                用户
              </th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
                日期
              </th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
                周期
              </th>
              <th class="px-5 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
                奖励
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 bg-white dark:divide-dark-800 dark:bg-dark-950">
            <tr v-for="row in records" :key="row.user_id + '-' + row.date">
              <td class="whitespace-nowrap px-5 py-3 text-sm text-gray-800 dark:text-dark-100">
                <span>{{ row.email || '#' + row.user_id }}</span>
                <span class="ml-1 text-xs text-gray-400">#{{ row.user_id }}</span>
              </td>
              <td class="whitespace-nowrap px-5 py-3 text-sm text-gray-700 dark:text-dark-200">
                {{ row.date }}
              </td>
              <td class="whitespace-nowrap px-5 py-3 text-sm text-gray-700 dark:text-dark-200">
                第 {{ row.streak_day }} 天
              </td>
              <td class="whitespace-nowrap px-5 py-3 text-right text-sm font-semibold text-emerald-700 dark:text-emerald-300">
                {{ money(row.reward) }}
              </td>
            </tr>
            <tr v-if="!records.length && !loading">
              <td colspan="4" class="px-5 py-10 text-center text-sm text-gray-500 dark:text-dark-400">
                暂无签到记录
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div
        v-if="total > pageSize"
        class="flex items-center justify-between gap-3 border-t border-gray-100 p-4 dark:border-dark-800"
      >
        <button
          type="button"
          class="btn btn-secondary px-3 py-2"
          :disabled="page <= 1 || loading"
          @click="changePage(-1)"
        >
          上一页
        </button>
        <span class="text-xs text-gray-500 dark:text-dark-400">
          第 {{ page }} / {{ totalPages }} 页 · 共 {{ total }} 条
        </span>
        <button
          type="button"
          class="btn btn-secondary px-3 py-2"
          :disabled="page >= totalPages || loading"
          @click="changePage(1)"
        >
          下一页
        </button>
      </div>
    </section>
  </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  getCheckinConfig,
  getCheckinRecords,
  getCheckinStats,
  saveCheckinConfig,
  type CheckinRecord,
  type CheckinStats
} from '@/api/checkin'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()

const enabled = ref(false)
const rewards = ref<number[]>([0.1, 0.2, 0.3, 0.5, 1])
const stats = ref<CheckinStats>({
  today_users: 0,
  total_users: 0,
  total_checkins: 0,
  total_reward: 0
})
const records = ref<CheckinRecord[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const saving = ref(false)

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const statCards = computed(() => [
  { label: '今日签到人数', value: stats.value.today_users.toLocaleString() },
  { label: '累计签到人数', value: stats.value.total_users.toLocaleString() },
  { label: '累计签到次数', value: stats.value.total_checkins.toLocaleString() },
  { label: '累计发放奖励', value: money(stats.value.total_reward) }
])

function money(v: number | undefined | null): string {
  return '¥' + Number(v || 0).toFixed(2)
}

async function loadConfig() {
  try {
    const cfg = await getCheckinConfig()
    enabled.value = cfg.enabled
    if (Array.isArray(cfg.rewards) && cfg.rewards.length === 5) {
      rewards.value = cfg.rewards.slice(0, 5)
    }
  } catch (err) {
    console.error('Failed to load check-in config:', err)
    appStore.showError('读取签到配置失败')
  }
}

async function loadStats() {
  try {
    stats.value = await getCheckinStats()
  } catch (err) {
    console.error('Failed to load check-in stats:', err)
  }
}

async function loadRecords() {
  loading.value = true
  try {
    const data = await getCheckinRecords(page.value, pageSize)
    records.value = data.items
    total.value = data.total
  } catch (err) {
    console.error('Failed to load check-in records:', err)
    appStore.showError('读取签到记录失败')
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  if (rewards.value.length !== 5) {
    appStore.showError('必须配置 5 天奖励')
    return
  }
  for (let i = 0; i < rewards.value.length; i += 1) {
    const v = Number(rewards.value[i])
    if (!Number.isFinite(v) || v <= 0 || v > 1000000) {
      appStore.showError(`第 ${i + 1} 天奖励无效`)
      return
    }
  }
  saving.value = true
  try {
    const cfg = await saveCheckinConfig({
      enabled: enabled.value,
      rewards: rewards.value.map((v) => Number(v))
    })
    enabled.value = cfg.enabled
    rewards.value = cfg.rewards.slice(0, 5)
    appStore.showSuccess('签到配置已保存')
    await loadStats()
  } catch (err) {
    console.error('Failed to save check-in config:', err)
    appStore.showError('保存失败，请检查奖励数值')
  } finally {
    saving.value = false
  }
}

function changePage(delta: number) {
  const next = page.value + delta
  if (next < 1 || next > totalPages.value) return
  page.value = next
  void loadRecords()
}

function reload() {
  void loadStats()
  void loadRecords()
}

onMounted(() => {
  void loadConfig()
  void loadStats()
  void loadRecords()
})
</script>
