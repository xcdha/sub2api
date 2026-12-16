<template>
  <AppLayout>
    <section
      v-if="!myOrdersEnabled"
      class="card relative isolate overflow-hidden px-5 py-12 text-center sm:py-16"
      data-testid="my-orders-disabled-panel"
      aria-labelledby="order-access-title"
    >
      <div aria-hidden="true" class="pointer-events-none absolute inset-x-0 top-0 -z-10 h-48 bg-gradient-to-b from-primary-50/70 to-transparent dark:from-primary-900/15" />
      <div class="mx-auto flex max-w-sm flex-col items-center">
        <div aria-hidden="true" class="relative mb-6 flex h-20 w-20 items-center justify-center rounded-3xl border border-primary-100 bg-white text-primary-600 shadow-sm dark:border-primary-800/50 dark:bg-dark-800 dark:text-primary-400">
          <Icon name="document" size="xl" />
          <span class="absolute -bottom-1.5 -right-1.5 flex h-9 w-9 items-center justify-center rounded-xl bg-primary-600 text-white ring-4 ring-white dark:ring-dark-900">
            <Icon name="lock" size="sm" :stroke-width="2" />
          </span>
        </div>
        <h2 id="order-access-title" class="text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
          {{ settingsUnavailable ? t('payment.myOrdersCheckFailed') : t('payment.myOrdersDisabledTitle') }}
        </h2>
        <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-gray-400">
          {{ settingsUnavailable ? t('payment.myOrdersCheckFailedHint') : t('payment.myOrdersDisabledDescription') }}
        </p>
        <button
          type="button"
          class="btn btn-secondary mt-6"
          data-testid="my-orders-refresh-settings"
          :disabled="refreshingOrdersSetting"
          :aria-busy="refreshingOrdersSetting"
          @click="refreshMyOrdersSetting"
        >
          <Icon name="refresh" size="sm" aria-hidden="true" :class="{ 'animate-spin': refreshingOrdersSetting }" />
          {{ refreshingOrdersSetting ? t('common.loading') : t('payment.myOrdersRefreshSetting') }}
        </button>
        <p v-if="checkedAndClosed" role="status" class="mt-3 text-xs text-gray-500 dark:text-gray-400">
          {{ t('payment.myOrdersStillClosed') }}
        </p>
      </div>
    </section>
    <div v-else class="space-y-4">
      <!-- Filters -->
      <div class="card p-4">
        <div class="flex flex-wrap items-center gap-3">
          <Select v-model="currentFilter" :options="statusFilters" class="w-36" @change="handlePageChange(1)" />
          <div class="flex flex-1 items-center justify-end gap-2">
            <button @click="fetchOrders" :disabled="loading" class="btn btn-secondary" :title="t('common.refresh')">
              <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button v-if="canPurchase(appStore.cachedPublicSettings)" class="btn btn-primary" @click="router.push('/purchase')">{{ t('payment.result.backToRecharge') }}</button>
          </div>
        </div>
      </div>

      <!-- Table -->
      <OrderTable :orders="orders" :loading="loading">
        <template #actions="{ row }">
          <div class="flex items-center gap-2">
            <button v-if="row.status === 'PENDING'" @click="handleCancel(row.id)" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-yellow-600 hover:bg-yellow-50 dark:text-yellow-400 dark:hover:bg-yellow-900/20">
              <Icon name="x" size="sm" />
              <span>{{ t('payment.orders.cancel') }}</span>
            </button>
            <button v-if="canRequestRefund(row)" @click="openRefundDialog(row)" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-purple-600 hover:bg-purple-50 dark:text-purple-400 dark:hover:bg-purple-900/20">
              <Icon name="dollar" size="sm" />
              <span>{{ t('payment.orders.requestRefund') }}</span>
            </button>
          </div>
        </template>
      </OrderTable>

      <!-- Pagination -->
      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </div>

    <!-- Cancel Confirm Dialog -->
    <BaseDialog v-if="myOrdersEnabled" :show="!!cancelTargetId" :title="t('payment.orders.cancel')" width="narrow" @close="cancelTargetId = null">
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('payment.confirmCancel') }}</p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="cancelTargetId = null">{{ t('common.cancel') }}</button>
          <button class="btn btn-danger" :disabled="actionLoading" @click="confirmCancel">{{ actionLoading ? t('common.processing') : t('payment.orders.cancel') }}</button>
        </div>
      </template>
    </BaseDialog>

    <!-- Refund Dialog -->
    <BaseDialog v-if="myOrdersEnabled" :show="!!refundTarget" :title="t('payment.orders.requestRefund')" @close="refundTarget = null">
      <div v-if="refundTarget" class="space-y-4">
        <div class="rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
          <div class="flex justify-between text-sm">
            <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderId') }}</span>
            <span class="font-mono text-gray-900 dark:text-white">#{{ refundTarget.id }}</span>
          </div>
          <div class="mt-2 flex justify-between text-sm">
            <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.amount') }}</span>
            <span class="text-gray-900 dark:text-white">${{ refundTarget.amount.toFixed(2) }}</span>
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('payment.refundReason') }}</label>
          <textarea v-model="refundReason" rows="3" class="input mt-1 w-full" :placeholder="t('payment.refundReasonPlaceholder')" />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="refundTarget = null">{{ t('common.cancel') }}</button>
          <button class="btn btn-primary" :disabled="actionLoading || !refundReason.trim()" @click="confirmRefund">{{ actionLoading ? t('common.processing') : t('payment.orders.requestRefund') }}</button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { canPurchase } from '@/utils/siteBillingMode'
import { paymentAPI } from '@/api/payment'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import type { PaymentOrder } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderTable from '@/components/payment/OrderTable.vue'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const myOrdersEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.myOrders))
const refreshingOrdersSetting = ref(false)
const checkFailed = ref(false)
const checkedAndClosed = ref(false)
const settingsUnavailable = computed(() => checkFailed.value || !appStore.cachedPublicSettings)

const loading = ref(false)
const actionLoading = ref(false)
const orders = ref<PaymentOrder[]>([])
const refundEligibleProviders = ref<Set<string>>(new Set())
const currentFilter = ref('')
const cancelTargetId = ref<number | null>(null)
const refundTarget = ref<PaymentOrder | null>(null)
const refundReason = ref('')
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
let orderRequestGeneration = 0
let eligibilityGeneration = 0

const statusFilters = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
])

async function refreshMyOrdersSetting() {
  if (refreshingOrdersSetting.value) return
  refreshingOrdersSetting.value = true
  checkedAndClosed.value = false
  try {
    const settings = await appStore.fetchPublicSettings(true)
    checkFailed.value = !settings
    checkedAndClosed.value = !!settings && !myOrdersEnabled.value
  } catch {
    checkFailed.value = true
  } finally {
    refreshingOrdersSetting.value = false
  }
}

// A tab can have older public settings than the order API. Revoke access locally
// as soon as either of the page's requests reports the switch was turned off.
function handleOrdersDisabled(err: unknown): boolean {
  if (extractApiErrorCode(err) !== 'MY_ORDERS_DISABLED') return false
  if (appStore.cachedPublicSettings) appStore.cachedPublicSettings.my_orders_enabled = false
  return true
}

async function fetchOrders() {
  if (!myOrdersEnabled.value) return
  const requestGeneration = ++orderRequestGeneration
  loading.value = true
  try {
    const res = await paymentAPI.getMyOrders({
      page: pagination.page,
      page_size: pagination.page_size,
      status: currentFilter.value || undefined,
    })
    if (!myOrdersEnabled.value || requestGeneration !== orderRequestGeneration) return
    orders.value = res.data.items || []
    pagination.total = res.data.total || 0
  } catch (err: unknown) {
    if (myOrdersEnabled.value && requestGeneration === orderRequestGeneration && !handleOrdersDisabled(err)) {
      appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
    }
  } finally {
    if (requestGeneration === orderRequestGeneration) loading.value = false
  }
}

function handlePageChange(page: number) { pagination.page = page; fetchOrders() }
function handlePageSizeChange(size: number) { pagination.page_size = size; pagination.page = 1; fetchOrders() }

function handleCancel(orderId: number) { cancelTargetId.value = orderId }

async function confirmCancel() {
  if (!myOrdersEnabled.value || !cancelTargetId.value) return
  actionLoading.value = true
  try {
    await paymentAPI.cancelOrder(cancelTargetId.value)
    appStore.showSuccess(t('common.success'))
    cancelTargetId.value = null
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function openRefundDialog(order: PaymentOrder) { refundTarget.value = order; refundReason.value = '' }

async function confirmRefund() {
  if (!myOrdersEnabled.value || !refundTarget.value || !refundReason.value.trim()) return
  actionLoading.value = true
  try {
    await paymentAPI.requestRefund(refundTarget.value.id, { reason: refundReason.value.trim() })
    appStore.showSuccess(t('common.success'))
    refundTarget.value = null
    refundReason.value = ''
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function canRequestRefund(order: PaymentOrder): boolean {
  if (order.status !== 'COMPLETED') return false
  if (!order.provider_instance_id) return false
  return refundEligibleProviders.value.has(order.provider_instance_id)
}

async function loadRefundEligibility() {
  if (!myOrdersEnabled.value) return
  const generation = ++eligibilityGeneration
  try {
    const res = await paymentAPI.getRefundEligibleProviders()
    if (generation !== eligibilityGeneration || !myOrdersEnabled.value) return
    refundEligibleProviders.value = new Set(res.data.provider_instance_ids || [])
  } catch (err) {
    // Other errors leave the refund button hidden.
    if (generation === eligibilityGeneration) handleOrdersDisabled(err)
  }
}

watch(myOrdersEnabled, (enabled) => {
  if (enabled) {
    checkFailed.value = false
    checkedAndClosed.value = false
    void fetchOrders()
    void loadRefundEligibility()
    return
  }
  orderRequestGeneration++
  eligibilityGeneration++
  orders.value = []
  refundEligibleProviders.value.clear()
  currentFilter.value = ''
  pagination.page = 1
  pagination.total = 0
  loading.value = false
  cancelTargetId.value = null
  refundTarget.value = null
  refundReason.value = ''
}, { immediate: true })
</script>
