<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="flex flex-wrap items-center gap-3">
          <!-- Left: Search + Filters -->
          <div class="flex-1 sm:max-w-64">
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="t('admin.redeem.searchCodes')"
              class="input"
              @input="handleSearch"
            />
          </div>
          <Select
            v-model="filters.status"
            :options="filterStatusOptions"
            class="w-36"
            @change="handleStatusChange"
          />

          <!-- Right: Action buttons -->
          <div class="flex flex-1 flex-wrap items-center justify-end gap-2">
            <button
              @click="loadCodes"
              :disabled="loading"
              class="btn btn-secondary"
              :title="t('common.refresh')"
            >
              <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button @click="handleExportCodes" class="btn btn-secondary">
              {{ t('admin.redeem.exportCsv') }}
            </button>
            <button
              v-if="filters.status === 'unused' || filters.status === 'active'"
              @click="showDeleteUnusedDialog = true"
              class="btn btn-danger"
            >
              {{ t('admin.redeem.deleteAllUnused') }}
            </button>
            <button
              data-test="batch-update-open"
              @click="openBatchUpdateDialog"
              :disabled="selectedCount === 0 || batchUpdating"
              class="btn btn-secondary"
            >
              <Icon name="edit" size="md" class="mr-2" />
              {{ t('admin.redeem.batchUpdate') }}
            </button>
            <button data-test="generate-open" @click="showGenerateDialog = true" class="btn btn-primary">
              {{ t('admin.redeem.generateCodes') }}
            </button>
          </div>
        </div>
        <div class="mt-3 flex w-full gap-2 overflow-x-auto border-b border-gray-200 pb-1 dark:border-dark-700" role="tablist" :aria-label="t('admin.redeem.codesByType')">
          <button
            v-for="tab in redeemTypeTabs"
            :key="tab.value"
            type="button"
            role="tab"
            :aria-selected="filters.type === tab.value"
            :data-test="`redeem-type-tab-${tab.value}`"
            class="shrink-0 rounded-t-lg border-b-2 px-3 py-2 text-sm font-medium transition-colors"
            :class="filters.type === tab.value ? 'border-primary-600 text-primary-700 dark:text-primary-300' : 'border-transparent text-gray-500 hover:text-gray-800 dark:text-gray-400 dark:hover:text-gray-200'"
            @click="selectTypeTab(tab.value)"
          >
            {{ tab.label }}
          </button>
        </div>
      </template>

      <template #table>
        <DataTable
          :columns="columns"
          :data="codes"
          :loading="loading"
          :server-side-sort="true"
          default-sort-key="id"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #header-select>
            <input
              data-test="select-all-codes"
              type="checkbox"
              class="h-4 w-4 cursor-pointer rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="allSelectableVisibleSelected"
              @click.stop
              @change="toggleSelectAllVisible($event)"
            />
          </template>

          <template #cell-select="{ row }">
            <input
              data-test="select-code"
              type="checkbox"
              class="h-4 w-4 cursor-pointer rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="selectedCodeIds.has(row.id)"
              @click.stop
              @change="toggleSelectRow(row.id, $event)"
            />
          </template>

          <template #cell-code="{ value }">
            <div class="flex items-center space-x-2">
              <code class="font-mono text-sm text-gray-900 dark:text-gray-100">{{ value }}</code>
              <button
                @click="copyToClipboard(value)"
                :class="[
                  'flex items-center transition-colors',
                  copiedCode === value
                    ? 'text-green-500'
                    : 'text-gray-400 hover:text-gray-600 dark:hover:text-gray-300'
                ]"
                :title="copiedCode === value ? t('admin.redeem.copied') : t('keys.copyToClipboard')"
              >
                <Icon v-if="copiedCode !== value" name="copy" size="sm" :stroke-width="2" />
                <svg v-else class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M5 13l4 4L19 7"
                  />
                </svg>
              </button>
            </div>
          </template>

          <template #cell-type="{ value }">
            <span
              :class="[
                'badge',
                value === 'balance'
                  ? 'badge-success'
                  : value === 'subscription'
                    ? 'badge-warning'
                    : 'badge-primary'
              ]"
            >
              {{ t('admin.redeem.types.' + value) }}
            </span>
          </template>

          <template #cell-value="{ value, row }">
            <span class="text-sm font-medium text-gray-900 dark:text-white">
              <template v-if="row.type === 'balance'">${{ value.toFixed(2) }}</template>
              <template v-else-if="row.type === 'subscription'">
                {{ row.validity_days || 30 }} {{ t('admin.redeem.days') }}
                <span v-if="row.group" class="ml-1 text-xs text-gray-500 dark:text-gray-400"
                  >({{ row.group.name }})</span
                >
              </template>
              <template v-else>{{ value }}</template>
            </span>
          </template>

          <template #cell-usage="{ row }">
            <span class="text-sm text-gray-700 dark:text-gray-200">
              {{ row.used_count ?? (row.status === 'used' ? 1 : 0) }} /
              {{ row.max_uses === 0 ? t('admin.redeem.unlimited') : (row.max_uses ?? 1) }}
            </span>
          </template>

          <template #cell-source="{ value, row }">
            <span class="text-xs text-gray-500 dark:text-gray-400">
              {{ row.type.startsWith('admin_') || value === 'admin_adjustment' ? t('admin.redeem.sources.adminAdjustment') : t('admin.redeem.sources.' + (value || 'legacy')) }}
            </span>
          </template>

          <template #cell-status="{ value }">
            <span
              :class="[
                'badge',
                value === 'unused' || value === 'active'
                  ? 'badge-success'
                  : value === 'used'
                    ? 'badge-gray'
                    : 'badge-danger'
              ]"
            >
              {{ t('admin.redeem.status.' + value) }}
            </span>
          </template>

          <template #cell-used_by="{ value, row }">
            <span class="text-sm text-gray-500 dark:text-dark-400">
              {{ row.user?.email || (value ? t('admin.redeem.userPrefix', { id: value }) : '-') }}
            </span>
          </template>

          <template #cell-used_at="{ value }">
            <span class="text-sm text-gray-500 dark:text-dark-400">{{
              value ? formatDateTime(value) : '-'
            }}</span>
          </template>

          <template #cell-expires_at="{ value, row }">
            <span
              :class="[
                'text-sm',
                row.status === 'expired'
                  ? 'text-red-600 dark:text-red-400'
                  : 'text-gray-500 dark:text-dark-400'
              ]"
            >
              {{ value ? formatDateTime(value) : t('admin.redeem.neverExpires') }}
            </span>
          </template>

          <template #cell-actions="{ row }">
            <div class="flex items-center space-x-1">
              <button
                data-test="edit-code"
                @click="openEditDialog(row)"
                class="rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-primary-50 hover:text-primary-600 dark:hover:bg-primary-900/20 dark:hover:text-primary-400"
                :title="t('common.edit')"
              >
                <Icon name="edit" size="sm" />
              </button>
              <button
                v-if="(row.used_count ?? 0) > 0"
                data-test="view-redemptions"
                @click="openRedemptionHistory(row)"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-primary-50 hover:text-primary-600 dark:hover:bg-primary-900/20 dark:hover:text-primary-400"
                :title="t('admin.redeem.viewRedemptions')"
              >
                <Icon name="clock" size="sm" />
                <span class="text-xs">{{ t('admin.redeem.viewRedemptions') }}</span>
              </button>
              <button
                data-test="delete-code"
                @click="handleDelete(row)"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20 dark:hover:text-red-400"
              >
                <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
                  />
                </svg>
                <span class="text-xs">{{ t('common.delete') }}</span>
              </button>
            </div>
          </template>
        </DataTable>
      </template>

      <template #pagination>
        <div
          v-if="selectedCount > 0"
          class="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-lg bg-primary-50 p-3 dark:bg-primary-900/20"
        >
          <span class="text-sm font-medium text-primary-900 dark:text-primary-100">
            {{ t('admin.redeem.selectedCount', { count: selectedCount }) }}
          </span>
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="text-xs font-medium text-primary-700 hover:text-primary-800 dark:text-primary-300 dark:hover:text-primary-200"
              @click="clearSelectedCodes"
            >
              {{ t('admin.redeem.clearSelection') }}
            </button>
            <button
              type="button"
              class="btn btn-danger btn-sm"
              data-test="batch-delete-open"
              :disabled="batchDeleting"
              @click="openBatchDeleteDialog"
            >
              {{ t('admin.redeem.batchDeleteSelected') }}
            </button>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              @click="openBatchUpdateDialog"
            >
              {{ t('admin.redeem.batchUpdate') }}
            </button>
          </div>
        </div>

        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />

      </template>
    </TablePageLayout>

    <!-- Delete Confirmation Dialog -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.redeem.deleteCode')"
      :message="t('admin.redeem.deleteCodeConfirm')"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />

    <!-- Batch delete selected codes -->
    <ConfirmDialog
      :show="showBatchDeleteDialog"
      :title="t('admin.redeem.batchDeleteTitle')"
      :message="t('admin.redeem.batchDeleteConfirm', { count: selectedCount })"
      :confirm-text="t('admin.redeem.batchDeleteSelected')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmBatchDelete"
      @cancel="showBatchDeleteDialog = false"
    />

    <!-- Delete Unused Codes Dialog -->
    <ConfirmDialog
      :show="showDeleteUnusedDialog"
      :title="t('admin.redeem.deleteAllUnused')"
      :message="t('admin.redeem.deleteAllUnusedConfirm')"
      :confirm-text="t('admin.redeem.deleteAll')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDeleteUnused"
      @cancel="showDeleteUnusedDialog = false"
    />

    <!-- Single code editor -->
    <Teleport to="body">
      <div v-if="showEditDialog" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="fixed inset-0 bg-black/50" @click="closeEditDialog"></div>
        <div class="relative z-10 w-full max-w-lg rounded-xl bg-white p-6 shadow-xl dark:bg-dark-800">
          <h2 class="mb-4 text-lg font-semibold text-gray-900 dark:text-white">{{ t('admin.redeem.editCodeTitle') }}</h2>
          <form class="space-y-4" data-test="redeem-edit-form" @submit.prevent="saveEditedCode">
            <label class="block">
              <span class="input-label">{{ t('admin.redeem.columns.code') }}</span>
              <input v-model.trim="editForm.code" class="input font-mono" required :disabled="editingHasRedemptions || editingSystemLedgerEntry" data-test="edit-code-input" />
            </label>
            <template v-if="!editingSystemLedgerEntry">
              <div class="block">
                <label class="input-label" for="edit-type-select">{{ t('admin.redeem.codeType') }}</label>
                <Select id="edit-type-select" v-model="editForm.type" :options="typeOptions" data-test="edit-type-select" />
              </div>
              <div v-if="editForm.type !== 'invitation'" class="block">
                <label class="input-label" for="edit-code-value">{{ t('admin.redeem.columns.value') }}</label>
                <input id="edit-code-value" v-model.number="editForm.value" class="input" type="number" step="0.00000001" required data-test="edit-value-input" />
              </div>
              <div v-if="editForm.type === 'invitation'" class="rounded-lg bg-blue-50 p-3 text-sm text-blue-700 dark:bg-blue-900/20 dark:text-blue-300">
                {{ t('admin.redeem.invitationHint') }}
              </div>
              <template v-if="editForm.type === 'subscription'">
                <div class="block">
                  <label class="input-label" for="edit-group-select">{{ t('admin.redeem.selectGroup') }}</label>
                  <Select id="edit-group-select" v-model="editForm.group_id" :options="subscriptionGroupOptions" :placeholder="t('admin.redeem.selectGroupPlaceholder')" data-test="edit-group-select" />
                </div>
                <div class="block">
                  <label class="input-label" for="edit-validity-days">{{ t('admin.redeem.validityDays') }}</label>
                  <input id="edit-validity-days" v-model.number="editForm.validity_days" class="input" type="number" min="-36500" max="36500" required data-test="edit-validity-input" />
                </div>
              </template>
              <div class="block">
                <label class="input-label" for="edit-status-select">{{ t('admin.redeem.batchFields.status') }}</label>
                <Select id="edit-status-select" v-model="editForm.status" :options="editStatusOptions" data-test="edit-status-select" />
              </div>
              <div class="block">
                <label class="input-label" for="edit-max-uses">{{ t('admin.redeem.maxUses') }}</label>
                <input id="edit-max-uses" v-model.number="editForm.max_uses" class="input" type="number" min="0" step="1" data-test="edit-max-uses-input" />
                <span class="input-hint">{{ t('admin.redeem.maxUsesHint') }}</span>
              </div>
              <div class="block">
                <span class="input-label">{{ t('admin.redeem.columns.expiresAt') }}</span>
                <div class="flex items-center gap-2" data-test="edit-expiry-control">
                  <Select
                    id="edit-expiry-option"
                    v-model="editForm.expiry_option"
                    :options="redeemCodeExpiryOptions"
                    class="min-w-0 flex-1"
                    data-test="edit-expiry-option"
                    @change="handleEditExpiryOptionChange"
                  />
                  <div v-if="editForm.expiry_option === 'custom'" class="flex min-w-0 flex-1 items-center gap-1">
                    <input
                      ref="editExpiresInputRef"
                      v-model="editForm.expires_at_local"
                      class="input min-w-0 flex-1 scheme-light dark:scheme-dark"
                      type="datetime-local"
                      :aria-label="t('admin.redeem.customExpiry')"
                      data-test="edit-expires-input"
                    />
                    <button
                      type="button"
                      class="btn btn-secondary shrink-0 px-3"
                      :aria-label="t('admin.redeem.openDatePicker')"
                      :title="t('admin.redeem.openDatePicker')"
                      data-test="edit-expires-picker"
                      @click="openDateTimePicker(editExpiresInputRef)"
                    >
                      <Icon name="calendar" size="sm" />
                    </button>
                  </div>
                </div>
                <span v-if="editForm.expiry_option === 'custom'" class="input-hint">
                  {{ t('admin.redeem.localTimeZoneHint', { timezone: browserTimeZone }) }}
                </span>
              </div>
            </template>
            <label class="block">
              <span class="input-label">{{ t('admin.redeem.batchFields.notes') }}</span>
              <textarea v-model="editForm.notes" rows="2" class="input" data-test="edit-notes-input" />
            </label>
            <div class="flex justify-end gap-3 pt-2">
              <button type="button" class="btn btn-secondary" @click="closeEditDialog">{{ t('common.cancel') }}</button>
              <button type="submit" class="btn btn-primary" :disabled="savingEdit" data-test="edit-submit">{{ savingEdit ? t('common.submitting') : t('common.save') }}</button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- Redemption history for a reusable code -->
    <Teleport to="body">
      <div v-if="showRedemptionHistory" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="fixed inset-0 bg-black/50" @click="closeRedemptionHistory"></div>
        <div class="relative z-10 max-h-[85vh] w-full max-w-3xl overflow-auto rounded-xl bg-white p-6 shadow-xl dark:bg-dark-800" role="dialog" aria-modal="true" @keydown.esc="closeRedemptionHistory">
          <div class="mb-4 flex items-start justify-between gap-4">
            <div><h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('admin.redeem.redemptionHistoryTitle') }}</h2><p class="font-mono text-sm text-gray-500">{{ historyCode?.code || redemptionHistory[0]?.code }}</p></div>
            <button class="btn btn-secondary btn-sm" @click="closeRedemptionHistory">{{ t('common.close') }}</button>
          </div>
          <div v-if="historyLoading" class="py-8 text-center text-gray-500">{{ t('common.loading') }}</div>
          <div v-else-if="redemptionHistory.length" class="overflow-x-auto">
            <table class="min-w-full text-sm"><thead><tr><th class="p-2 text-left">{{ t('admin.redeem.redemptionUser') }}</th><th class="p-2 text-left">{{ t('admin.redeem.redemptionTime') }}</th><th class="p-2 text-left">{{ t('admin.redeem.columns.type') }}</th><th class="p-2 text-right">{{ t('admin.redeem.columns.value') }}</th><th class="p-2 text-left">{{ t('admin.redeem.columns.code') }}</th><th class="p-2 text-left">{{ t('admin.redeem.columns.expiresAt') }}</th><th class="p-2 text-left">{{ t('admin.redeem.columns.group') }}</th><th class="p-2 text-left">{{ t('admin.redeem.columns.notes') }}</th></tr></thead><tbody><tr v-for="entry in redemptionHistory" :key="entry.id" class="border-t border-gray-100 dark:border-dark-700"><td class="p-2">{{ entry.user_email || (entry.user_id ? t('admin.redeem.userPrefix', { id: entry.user_id }) : '-') }}</td><td class="p-2">{{ formatDateTime(entry.redeemed_at) }}<span v-if="entry.released_at" class="ml-2 text-xs text-gray-500">{{ t('admin.redeem.redemptionReleased') }}</span></td><td class="p-2">{{ t('admin.redeem.types.' + entry.type) }}</td><td class="p-2 text-right">{{ entry.value }}</td><td class="p-2 font-mono">{{ entry.code }}</td><td class="p-2">{{ entry.expires_at ? formatDateTime(entry.expires_at) : t('admin.redeem.neverExpires') }}</td><td class="p-2">{{ entry.group_name || '-' }}</td><td class="p-2">{{ entry.notes || '-' }}</td></tr></tbody></table>
          </div>
          <div v-else class="py-8 text-center text-gray-500">{{ t('admin.redeem.noRedemptions') }}</div>
          <div v-if="historyPagination.total > historyPagination.page_size" class="mt-4 flex items-center justify-end gap-3"><button class="btn btn-secondary btn-sm" :disabled="historyPagination.page <= 1" @click="loadRedemptionHistory(historyPagination.page - 1)">{{ t('common.previous') }}</button><span class="text-sm">{{ historyPagination.page }} / {{ Math.max(1, historyPagination.pages) }}</span><button class="btn btn-secondary btn-sm" :disabled="historyPagination.page >= historyPagination.pages" @click="loadRedemptionHistory(historyPagination.page + 1)">{{ t('common.next') }}</button></div>
        </div>
      </div>
    </Teleport>

    <!-- Generate Codes Dialog -->
    <Teleport to="body">
      <div v-if="showGenerateDialog" class="fixed inset-0 z-50 flex items-center justify-center">
        <div class="fixed inset-0 bg-black/50" @click="showGenerateDialog = false"></div>
        <div
          class="relative z-10 w-full max-w-md rounded-xl bg-white p-6 shadow-xl dark:bg-dark-800"
        >
          <h2 class="mb-4 text-lg font-semibold text-gray-900 dark:text-white">
            {{ t('admin.redeem.generateCodesTitle') }}
          </h2>
          <form data-test="generate-form" @submit.prevent="handleGenerateCodes" class="space-y-4">
            <div>
              <label class="input-label">{{ t('admin.redeem.codeType') }}</label>
              <Select v-model="generateForm.type" :options="typeOptions" data-test="generate-type-select" />
            </div>
            <!-- 余额/并发类型：显示数值输入 -->
            <div v-if="generateForm.type !== 'subscription' && generateForm.type !== 'invitation'">
              <label class="input-label">
                {{
                  generateForm.type === 'balance'
                    ? t('admin.redeem.amount')
                    : t('admin.redeem.columns.value')
                }}
              </label>
              <input
                v-model.number="generateForm.value"
                type="number"
                :step="generateForm.type === 'balance' ? '0.01' : '1'"
                :min="generateForm.type === 'balance' ? '0.01' : '1'"
                required
                class="input"
              />
            </div>
            <!-- 邀请码类型：显示提示信息 -->
            <div v-if="generateForm.type === 'invitation'" class="rounded-lg bg-blue-50 p-3 dark:bg-blue-900/20">
              <p class="text-sm text-blue-700 dark:text-blue-300">
                {{ t('admin.redeem.invitationHint') }}
              </p>
            </div>
            <!-- 订阅类型：显示分组选择和有效天数 -->
            <template v-if="generateForm.type === 'subscription'">
              <div>
                <label class="input-label">{{ t('admin.redeem.selectGroup') }}</label>
                <Select
                  v-model="generateForm.group_id"
                  :options="subscriptionGroupOptions"
                  :placeholder="t('admin.redeem.selectGroupPlaceholder')"
                >
                  <template #selected="{ option }">
                    <GroupBadge
                      v-if="option"
                      :name="(option as unknown as GroupOption).label"
                      :platform="(option as unknown as GroupOption).platform"
                      :subscription-type="(option as unknown as GroupOption).subscriptionType"
                      :rate-multiplier="(option as unknown as GroupOption).rate"
                    />
                    <span v-else class="text-gray-400">{{
                      t('admin.redeem.selectGroupPlaceholder')
                    }}</span>
                  </template>
                  <template #option="{ option, selected }">
                    <GroupOptionItem
                      :name="(option as unknown as GroupOption).label"
                      :platform="(option as unknown as GroupOption).platform"
                      :subscription-type="(option as unknown as GroupOption).subscriptionType"
                      :rate-multiplier="(option as unknown as GroupOption).rate"
                      :description="(option as unknown as GroupOption).description"
                      :selected="selected"
                    />
                  </template>
                </Select>
              </div>
              <div>
                <label class="input-label">{{ t('admin.redeem.validityDays') }}</label>
                <input
                  v-model.number="generateForm.validity_days"
                  type="number"
                  min="1"
                  max="36500"
                  required
                  class="input"
                />
              </div>
            </template>
            <div>
              <label class="input-label">{{ t('admin.redeem.codeExpiry') }}</label>
              <div class="grid grid-cols-2 gap-2 sm:grid-cols-5">
                <button
                  v-for="option in redeemCodeExpiryOptions"
                  :key="option.value"
                  type="button"
                  :data-test="`generate-expiry-option-${option.value}`"
                  @click="selectGenerateExpiryOption(option.value)"
                  :class="[
                    'rounded-lg border px-3 py-2 text-sm transition-colors',
                    generateForm.expiry_option === option.value
                      ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/20 dark:text-primary-300'
                      : 'border-gray-200 text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:text-gray-300 dark:hover:bg-dark-700'
                  ]"
                >
                  {{ option.label }}
                </button>
              </div>
              <div v-if="generateForm.expiry_option === 'custom'" class="mt-2 flex items-center gap-2">
                <input
                  ref="generateExpiresInputRef"
                  v-model="generateForm.custom_expires_at_local"
                  type="datetime-local"
                  required
                  class="input min-w-0 flex-1 scheme-light dark:scheme-dark"
                  :aria-label="t('admin.redeem.customExpiry')"
                  :title="t('admin.redeem.customExpiry')"
                  data-test="generate-expires-input"
                />
                <button
                  type="button"
                  class="btn btn-secondary shrink-0 px-3"
                  :aria-label="t('admin.redeem.openDatePicker')"
                  :title="t('admin.redeem.openDatePicker')"
                  data-test="generate-expires-picker"
                  @click="openDateTimePicker(generateExpiresInputRef)"
                >
                  <Icon name="calendar" size="sm" />
                </button>
              </div>
            </div>
            <div>
              <label class="input-label">{{ t('admin.redeem.maxUses') }}</label>
              <input v-model.number="generateForm.max_uses" type="number" min="0" step="1" class="input" data-test="generate-max-uses-input" />
              <p class="input-hint">{{ t('admin.redeem.maxUsesHint') }}</p>
            </div>
            <div>
              <label class="input-label">{{ t('admin.redeem.count') }}</label>
              <input
                v-model.number="generateForm.count"
                type="number"
                min="1"
                max="100"
                required
                class="input"
              />
            </div>
            <div class="flex justify-end gap-3 pt-2">
              <button type="button" @click="showGenerateDialog = false" class="btn btn-secondary">
                {{ t('common.cancel') }}
              </button>
              <button type="submit" :disabled="generating" class="btn btn-primary">
                {{ generating ? t('admin.redeem.generating') : t('admin.redeem.generate') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- Batch Update Dialog -->
    <Teleport to="body">
      <div
        v-if="showBatchUpdateDialog"
        class="fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fixed inset-0 bg-black/50" @click="closeBatchUpdateDialog"></div>
        <div
          class="relative z-10 w-full max-w-lg rounded-xl bg-white p-6 shadow-xl dark:bg-dark-800"
        >
          <h2 class="mb-1 text-lg font-semibold text-gray-900 dark:text-white">
            {{ t('admin.redeem.batchUpdateTitle') }}
          </h2>
          <p class="mb-4 text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.redeem.selectedCount', { count: selectedCount }) }}
          </p>

          <form data-test="batch-update-form" class="space-y-4" @submit.prevent="handleBatchUpdate">
            <div v-if="!selectedContainsSystemLedger" class="grid gap-4 sm:grid-cols-2">
              <div class="block space-y-2">
                <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                  <input data-test="batch-field-type" v-model="batchUpdateForm.update_type" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                  {{ t('admin.redeem.batchFields.type') }}
                </label>
                <Select v-if="batchUpdateForm.update_type" v-model="batchUpdateForm.type" :options="typeOptions" data-test="batch-type-select" />
              </div>
              <div v-if="!(batchUpdateForm.update_type && batchUpdateForm.type === 'invitation')" class="block space-y-2">
                <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                  <input data-test="batch-field-value" v-model="batchUpdateForm.update_value" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                  {{ t('admin.redeem.batchFields.value') }}
                </label>
                <input v-if="batchUpdateForm.update_value" v-model.number="batchUpdateForm.value" class="input" type="number" step="0.00000001" data-test="batch-value-input" />
              </div>
              <div class="block space-y-2">
                <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                  <input data-test="batch-field-max-uses" v-model="batchUpdateForm.update_max_uses" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                  {{ t('admin.redeem.batchFields.maxUses') }}
                </label>
                <input v-if="batchUpdateForm.update_max_uses" v-model.number="batchUpdateForm.max_uses" class="input" type="number" min="0" step="1" data-test="batch-max-uses-input" />
                <span v-if="batchUpdateForm.update_max_uses" class="input-hint">{{ t('admin.redeem.maxUsesHint') }}</span>
              </div>
              <div class="block space-y-2">
                <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                  <input data-test="batch-field-validity-days" v-model="batchUpdateForm.update_validity_days" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                  {{ t('admin.redeem.validityDays') }}
                </label>
                <input v-if="batchUpdateForm.update_validity_days" v-model.number="batchUpdateForm.validity_days" class="input" type="number" min="-36500" max="36500" data-test="batch-validity-input" />
              </div>
              <div class="block space-y-2">
                <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                  <input data-test="batch-field-group" v-model="batchUpdateForm.update_group_id" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                  {{ t('admin.redeem.batchFields.group') }}
                </label>
                <Select v-if="batchUpdateForm.update_group_id" v-model="batchUpdateForm.group_id" :options="batchGroupOptions" :placeholder="t('admin.redeem.selectGroupPlaceholder')" data-test="batch-group-select" />
              </div>
              <div class="block space-y-2">
                <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                  <input data-test="batch-field-status" v-model="batchUpdateForm.update_status" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                  {{ t('admin.redeem.batchFields.status') }}
                </label>
                <Select v-if="batchUpdateForm.update_status" v-model="batchUpdateForm.status" :options="batchStatusOptions" data-test="batch-status-select" />
              </div>
              <div class="block space-y-2">
                <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                  <input data-test="batch-field-expires-at" v-model="batchUpdateForm.update_expires_at" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                  {{ t('admin.redeem.batchFields.expiresAt') }}
                </label>
                <template v-if="batchUpdateForm.update_expires_at">
                  <div class="flex items-center gap-2" data-test="batch-expiry-control">
                    <Select
                      v-model="batchUpdateForm.expires_mode"
                      :options="batchExpiryModeOptions"
                      class="min-w-0 flex-1"
                      data-test="batch-expiry-mode"
                      @change="handleBatchExpiryModeChange"
                    />
                    <div v-if="batchUpdateForm.expires_mode === 'custom'" class="flex min-w-0 flex-1 items-center gap-1">
                      <input
                        ref="batchExpiresInputRef"
                        v-model="batchUpdateForm.expires_at_local"
                        type="datetime-local"
                        class="input min-w-0 flex-1 scheme-light dark:scheme-dark"
                        :aria-label="t('admin.redeem.customExpiry')"
                        data-test="batch-expires-input"
                      />
                      <button
                        type="button"
                        class="btn btn-secondary shrink-0 px-3"
                        :aria-label="t('admin.redeem.openDatePicker')"
                        :title="t('admin.redeem.openDatePicker')"
                        data-test="batch-expires-picker"
                        @click="openDateTimePicker(batchExpiresInputRef)"
                      >
                        <Icon name="calendar" size="sm" />
                      </button>
                    </div>
                  </div>
                  <span v-if="batchUpdateForm.expires_mode === 'custom'" class="input-hint">{{ t('admin.redeem.localTimeZoneHint', { timezone: browserTimeZone }) }}</span>
                </template>
              </div>
            </div>
            <p v-else class="rounded-lg bg-amber-50 p-3 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">{{ t('admin.redeem.systemLedgerNotesOnly') }}</p>
            <div class="space-y-2">
              <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
                <input data-test="batch-field-notes" v-model="batchUpdateForm.update_notes" type="checkbox" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
                {{ t('admin.redeem.batchFields.notes') }}
              </label>
              <textarea v-if="batchUpdateForm.update_notes" data-test="batch-notes-input" v-model="batchUpdateForm.notes" rows="3" class="input" :placeholder="t('admin.redeem.batchNotesPlaceholder')"></textarea>
            </div>

            <div class="flex justify-end gap-3 pt-2">
              <button type="button" @click="closeBatchUpdateDialog" class="btn btn-secondary">
                {{ t('common.cancel') }}
              </button>
              <button
                data-test="batch-update-submit"
                type="submit"
                :disabled="batchUpdating"
                class="btn btn-primary"
              >
                {{ batchUpdating ? t('common.submitting') : t('admin.redeem.batchUpdate') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- Generated Codes Result Dialog -->
    <Teleport to="body">
      <div v-if="showResultDialog" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="fixed inset-0 bg-black/50" @click="closeResultDialog"></div>
        <div class="relative z-10 w-full max-w-lg rounded-xl bg-white shadow-xl dark:bg-dark-800">
          <!-- Header -->
          <div
            class="flex items-center justify-between border-b border-gray-200 px-5 py-4 dark:border-dark-600"
          >
            <div class="flex items-center gap-3">
              <div
                class="flex h-10 w-10 items-center justify-center rounded-full bg-green-100 dark:bg-green-900/30"
              >
                <svg
                  class="h-5 w-5 text-green-600 dark:text-green-400"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M5 13l4 4L19 7"
                  />
                </svg>
              </div>
              <div>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.redeem.generatedSuccessfully') }}
                </h2>
                <p class="text-sm text-gray-500 dark:text-gray-400">
                  {{ t('admin.redeem.codesCreated', { count: generatedCodes.length }) }}
                </p>
              </div>
            </div>
            <button
              @click="closeResultDialog"
              class="rounded-lg p-1.5 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700 dark:hover:text-gray-300"
            >
              <Icon name="x" size="md" :stroke-width="2" />
            </button>
          </div>
          <!-- Content -->
          <div class="p-5">
            <div class="relative">
              <textarea
                readonly
                :value="generatedCodesText"
                :style="{ height: textareaHeight }"
                class="w-full resize-none rounded-lg border border-gray-200 bg-gray-50 p-3 font-mono text-sm text-gray-800 focus:outline-none dark:border-dark-600 dark:bg-dark-700 dark:text-gray-200"
              ></textarea>
            </div>
          </div>
          <!-- Footer -->
          <div
            class="flex justify-end gap-2 rounded-b-xl border-t border-gray-200 bg-gray-50 px-5 py-4 dark:border-dark-600 dark:bg-dark-700/50"
          >
            <button
              @click="copyGeneratedCodes"
              :class="[
                'btn flex items-center gap-2 transition-all',
                copiedAll ? 'btn-success' : 'btn-secondary'
              ]"
            >
              <Icon v-if="!copiedAll" name="copy" size="sm" :stroke-width="2" />
              <svg v-else class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M5 13l4 4L19 7"
                />
              </svg>
              {{ copiedAll ? t('admin.redeem.copied') : t('admin.redeem.copyAll') }}
            </button>
            <button @click="downloadGeneratedCodes" class="btn btn-primary flex items-center gap-2">
              <Icon name="download" size="sm" :stroke-width="2" />
              {{ t('admin.redeem.download') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { useTableSelection } from '@/composables/useTableSelection'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { adminAPI } from '@/api/admin'
import {
  formatDateTime,
  getBrowserTimeZone,
  parseDateTimeLocalInput
} from '@/utils/format'
import type {
  RedeemCode,
  RedeemCodeType,
  Group,
  GroupPlatform,
  SubscriptionType,
  BatchUpdateRedeemCodeFields,
  UpdateRedeemCodeFields,
  RedeemCodeRedemption
} from '@/types'
import type { Column } from '@/components/common/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard: clipboardCopy } = useClipboard()
const browserTimeZone = getBrowserTimeZone()

interface GroupOption {
  value: number
  label: string
  description: string | null
  platform: GroupPlatform
  subscriptionType: SubscriptionType
  rate: number
}

const showGenerateDialog = ref(false)
const showResultDialog = ref(false)
const generatedCodes = ref<RedeemCode[]>([])
const subscriptionGroups = ref<Group[]>([])

// 订阅类型分组选项
const subscriptionGroupOptions = computed(() => {
  return subscriptionGroups.value
    .filter((g) => g.subscription_type === 'subscription')
    .map((g) => ({
      value: g.id,
      label: g.name,
      description: g.description,
      platform: g.platform,
      subscriptionType: g.subscription_type,
      rate: g.rate_multiplier
    }))
})

const batchGroupOptions = computed(() => [
  { value: null, label: t('admin.redeem.clearGroup') },
  ...subscriptionGroupOptions.value
])

const generatedCodesText = computed(() => {
  return generatedCodes.value.map((code) => code.code).join('\n')
})

const textareaHeight = computed(() => {
  const lineCount = generatedCodes.value.length
  const lineHeight = 24 // approximate line height in px
  const padding = 24 // top + bottom padding
  const minHeight = 60
  const maxHeight = 240
  const calculatedHeight = Math.min(
    Math.max(lineCount * lineHeight + padding, minHeight),
    maxHeight
  )
  return `${calculatedHeight}px`
})

const copiedAll = ref(false)

const closeResultDialog = () => {
  showResultDialog.value = false
  generatedCodes.value = []
  copiedAll.value = false
}

const copyGeneratedCodes = async () => {
  const success = await clipboardCopy(generatedCodesText.value, t('admin.redeem.copied'))
  if (success) {
    copiedAll.value = true
    setTimeout(() => {
      copiedAll.value = false
    }, 2000)
  }
}

const downloadGeneratedCodes = () => {
  const blob = new Blob([generatedCodesText.value], { type: 'text/plain' })
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `redeem-codes-${new Date().toISOString().split('T')[0]}.txt`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}

const columns = computed<Column[]>(() => [
  { key: 'select', label: '' },
  { key: 'code', label: t('admin.redeem.columns.code') },
  { key: 'type', label: t('admin.redeem.columns.type'), sortable: true },
  { key: 'value', label: t('admin.redeem.columns.value'), sortable: true },
  { key: 'usage', label: t('admin.redeem.columns.usage') },
  { key: 'source', label: t('admin.redeem.columns.source') },
  { key: 'status', label: t('admin.redeem.columns.status'), sortable: true },
  { key: 'used_by', label: t('admin.redeem.columns.lastUsedBy') },
  { key: 'used_at', label: t('admin.redeem.columns.lastUsedAt'), sortable: true },
  { key: 'expires_at', label: t('admin.redeem.columns.expiresAt'), sortable: true },
  { key: 'actions', label: t('admin.redeem.columns.actions') }
])

const typeOptions = computed(() => [
  { value: 'balance', label: t('admin.redeem.balance') },
  { value: 'concurrency', label: t('admin.redeem.concurrency') },
  { value: 'subscription', label: t('admin.redeem.subscription') },
  { value: 'invitation', label: t('admin.redeem.invitation') }
])

type RedeemAdminListType = NonNullable<NonNullable<Parameters<typeof adminAPI.redeem.list>[2]>['type']>
type RedeemAdminTab = RedeemAdminListType | 'payment'
type RedeemAdminListFilters = NonNullable<Parameters<typeof adminAPI.redeem.list>[2]>

const redeemTypeTabs = computed(() => [
  { value: 'balance' as RedeemAdminTab, label: t('admin.redeem.types.balance') },
  { value: 'concurrency' as RedeemAdminTab, label: t('admin.redeem.types.concurrency') },
  { value: 'subscription' as RedeemAdminTab, label: t('admin.redeem.types.subscription') },
  { value: 'invitation' as RedeemAdminTab, label: t('admin.redeem.types.invitation') },
  { value: 'admin_balance' as RedeemAdminTab, label: t('admin.redeem.types.admin_balance') },
  { value: 'admin_concurrency' as RedeemAdminTab, label: t('admin.redeem.types.admin_concurrency') },
  { value: 'payment' as RedeemAdminTab, label: t('admin.redeem.sources.payment') }
])

const redeemTypePage = reactive<Record<RedeemAdminTab, number>>({
  balance: 1,
  concurrency: 1,
  subscription: 1,
  invitation: 1,
  admin_balance: 1,
  admin_concurrency: 1,
  payment: 1
})

const filterStatusOptions = computed(() => [
  { value: '', label: t('admin.redeem.allStatus') },
  { value: 'unused', label: t('admin.redeem.unused') },
  { value: 'active', label: t('admin.redeem.status.active') },
  { value: 'used', label: t('admin.redeem.used') },
  { value: 'expired', label: t('admin.redeem.status.expired') },
  { value: 'disabled', label: t('admin.redeem.status.disabled') }
])

const batchStatusOptions = computed(() => [
  { value: 'unused', label: t('admin.redeem.status.unused') },
  { value: 'active', label: t('admin.redeem.status.active') },
  { value: 'disabled', label: t('admin.redeem.status.disabled') },
  { value: 'expired', label: t('admin.redeem.status.expired') }
])

const batchExpiryModeOptions = computed(() => [
  { value: 'clear', label: t('admin.redeem.neverExpires') },
  { value: 'custom', label: t('admin.redeem.customExpiry') }
])

const codes = ref<RedeemCode[]>([])
const loading = ref(false)
const generating = ref(false)
const batchUpdating = ref(false)
const searchQuery = ref('')
const filters = reactive({
  type: 'balance' as RedeemAdminTab,
  status: ''
})
const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})
const sortState = reactive({
  sort_by: 'id',
  sort_order: 'desc' as 'asc' | 'desc'
})

let abortController: AbortController | null = null

const showDeleteDialog = ref(false)
const showDeleteUnusedDialog = ref(false)
const showBatchUpdateDialog = ref(false)
const showBatchDeleteDialog = ref(false)
const showEditDialog = ref(false)
const showRedemptionHistory = ref(false)
const deletingCode = ref<RedeemCode | null>(null)
const editingCode = ref<RedeemCode | null>(null)
const historyCode = ref<RedeemCode | null>(null)
const savingEdit = ref(false)
const batchDeleting = ref(false)
const historyLoading = ref(false)
const redemptionHistory = ref<RedeemCodeRedemption[]>([])
const historyPagination = reactive({ page: 1, page_size: 20, total: 0, pages: 0 })
let historyRequestGeneration = 0
const editStatusOptions = computed(() => [
  { value: 'unused', label: t('admin.redeem.status.unused') },
  { value: 'active', label: t('admin.redeem.status.active') },
  { value: 'used', label: t('admin.redeem.status.used') },
  { value: 'disabled', label: t('admin.redeem.status.disabled') },
  { value: 'expired', label: t('admin.redeem.status.expired') }
])
const editingHasRedemptions = computed(() => (editingCode.value?.used_count ?? 0) > 0)
const editingSystemLedgerEntry = computed(() => !!editingCode.value && isRestrictedLedgerEntry(editingCode.value))
const selectedContainsSystemLedger = computed(() => codes.value.some((code) => selectedCodeIds.value.has(code.id) && isRestrictedLedgerEntry(code)))
const editForm = reactive({
  code: '',
  type: 'balance' as RedeemCodeType,
  value: 0,
  max_uses: 1,
  expiry_option: 'never' as RedeemCodeExpiryOption,
  validity_days: 30,
  group_id: null as number | null,
  status: 'unused' as 'unused' | 'active' | 'used' | 'disabled' | 'expired',
  expires_at_local: '',
  notes: ''
})
const editExpiresInputRef = ref<HTMLInputElement | null>(null)
const batchExpiresInputRef = ref<HTMLInputElement | null>(null)
const generateExpiresInputRef = ref<HTMLInputElement | null>(null)
const copiedCode = ref<string | null>(null)

const {
  selectedSet: selectedCodeIds,
  selectedCount,
  select,
  deselect,
  clear: clearSelectedCodes
} = useTableSelection<RedeemCode>({
  rows: codes,
  getId: (code) => code.id
})

const batchUpdateForm = reactive({
  update_status: false,
  status: 'disabled' as 'unused' | 'active' | 'used' | 'disabled' | 'expired',
  update_type: false,
  type: 'balance' as RedeemCodeType,
  update_value: false,
  value: 0,
  update_max_uses: false,
  max_uses: 1,
  update_validity_days: false,
  validity_days: 30,
  update_expires_at: false,
  expires_mode: 'clear' as 'clear' | 'custom',
  expires_at_local: '',
  update_notes: false,
  notes: '',
  update_group_id: false,
  group_id: null as number | null
})

type RedeemCodeExpiryOption = 'never' | '1' | '3' | '7' | 'custom'

const redeemCodeExpiryOptions = computed<{ value: RedeemCodeExpiryOption; label: string }[]>(() => [
  { value: 'never', label: t('admin.redeem.neverExpires') },
  { value: '1', label: t('admin.redeem.expiryPresetDays', { days: 1 }) },
  { value: '3', label: t('admin.redeem.expiryPresetDays', { days: 3 }) },
  { value: '7', label: t('admin.redeem.expiryPresetDays', { days: 7 }) },
  { value: 'custom', label: t('admin.redeem.customExpiry') }
])

const generateForm = reactive({
  type: 'balance' as RedeemCodeType,
  value: 10,
  count: 1,
  group_id: null as number | null,
  validity_days: 30,
  expiry_option: 'never' as RedeemCodeExpiryOption,
  custom_expires_at_local: '',
  max_uses: 1
})

// 监听类型变化，邀请码类型时自动设置 value 为 0
watch(
  () => generateForm.type,
  (newType) => {
    if (newType === 'invitation') {
      generateForm.value = 0
    } else if (generateForm.value === 0) {
      generateForm.value = 10
    }
  }
)

const getRedeemTabFilters = (
  tab: RedeemAdminTab
): Pick<RedeemAdminListFilters, 'type' | 'source' | 'exclude_source'> =>
  tab === 'payment' ? { source: 'payment' } : { type: tab, exclude_source: 'payment' }

const buildRedeemQueryFilters = () => ({
  ...getRedeemTabFilters(filters.type),
  status: (filters.status || undefined) as 'active' | 'used' | 'expired' | 'unused' | 'disabled' | undefined,
  search: searchQuery.value || undefined,
  sort_by: sortState.sort_by,
  sort_order: sortState.sort_order
})

const loadCodes = async () => {
  // Selections are scoped to the currently loaded result set; avoid stale IDs
  // from another filter/page being submitted as a partial batch.
  clearSelectedCodes()
  if (abortController) {
    abortController.abort()
  }
  const currentController = new AbortController()
  abortController = currentController
  loading.value = true
  try {
    const response = await adminAPI.redeem.list(
      pagination.page,
      pagination.page_size,
      buildRedeemQueryFilters(),
      {
        signal: currentController.signal
      }
    )
    if (currentController.signal.aborted) {
      return
    }
    codes.value = response.items
    pagination.total = response.total
    pagination.pages = response.pages
  } catch (error: any) {
    if (
      currentController.signal.aborted ||
      error?.name === 'AbortError' ||
      error?.code === 'ERR_CANCELED'
    ) {
      return
    }
    appStore.showError(t('admin.redeem.failedToLoad'))
    console.error('Error loading redeem codes:', error)
  } finally {
    if (abortController === currentController && !currentController.signal.aborted) {
      loading.value = false
      abortController = null
    }
  }
}

let searchTimeout: ReturnType<typeof setTimeout>
const handleSearch = () => {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    resetRedeemTypePages()
    loadCodes()
  }, 300)
}

const resetRedeemTypePages = () => {
  for (const key of Object.keys(redeemTypePage) as RedeemAdminTab[]) redeemTypePage[key] = 1
  pagination.page = 1
}

const selectTypeTab = (type: RedeemAdminTab) => {
  if (filters.type === type) return
  filters.type = type
  pagination.page = redeemTypePage[type] || 1
  loadCodes()
}

const handleStatusChange = () => {
  resetRedeemTypePages()
  loadCodes()
}

const handlePageChange = (page: number) => {
  pagination.page = page
  redeemTypePage[filters.type] = page
  loadCodes()
}

const handlePageSizeChange = (pageSize: number) => {
  pagination.page_size = pageSize
  resetRedeemTypePages()
  loadCodes()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  sortState.sort_by = key
  sortState.sort_order = order
  resetRedeemTypePages()
  loadCodes()
}

const allSelectableVisibleSelected = computed(() => {
  const selectable = codes.value
  return selectable.length > 0 && selectable.every((code) => selectedCodeIds.value.has(code.id))
})

const toggleSelectRow = (id: number, event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.checked) {
    select(id)
    return
  }
  deselect(id)
}

const toggleSelectAllVisible = (event: Event) => {
  const target = event.target as HTMLInputElement
  for (const code of codes.value) {
    if (target.checked) select(code.id)
    else deselect(code.id)
  }
}

const getRedeemCodeExpiresInDays = () => {
  if (generateForm.expiry_option === 'never') {
    return undefined
  }
  if (generateForm.expiry_option === 'custom') {
    const expiresAt = parseDateTimeLocalInput(generateForm.custom_expires_at_local)
    if (expiresAt === null || expiresAt * 1000 <= Date.now()) return null
    return Math.ceil((expiresAt * 1000 - Date.now()) / (24 * 60 * 60 * 1000))
  }
  return Number(generateForm.expiry_option)
}

const openDateTimePicker = (input: HTMLInputElement | null) => {
  if (!input) return
  const pickerInput = input as HTMLInputElement & { showPicker?: () => void }
  if (typeof pickerInput.showPicker === 'function') {
    try {
      pickerInput.showPicker()
      return
    } catch {
      // Focus remains a workable fallback for browsers that expose but cannot open showPicker().
    }
  }
  input.focus()
}

const handleEditExpiryOptionChange = (value: unknown) => {
  if (value === 'custom') {
    void nextTick(() => openDateTimePicker(editExpiresInputRef.value))
  }
}

const handleBatchExpiryModeChange = (value: unknown) => {
  if (value === 'custom') {
    void nextTick(() => openDateTimePicker(batchExpiresInputRef.value))
  }
}

const selectGenerateExpiryOption = (value: RedeemCodeExpiryOption) => {
  generateForm.expiry_option = value
  if (value === 'custom') {
    void nextTick(() => openDateTimePicker(generateExpiresInputRef.value))
  }
}

const toDatetimeLocalInputValue = (date: Date) => {
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(
    date.getHours()
  )}:${pad(date.getMinutes())}`
}

const resetBatchUpdateForm = () => {
  batchUpdateForm.update_status = false
  batchUpdateForm.status = 'disabled'
  batchUpdateForm.update_type = false
  batchUpdateForm.type = 'balance'
  batchUpdateForm.update_value = false
  batchUpdateForm.value = 0
  batchUpdateForm.update_max_uses = false
  batchUpdateForm.max_uses = 1
  batchUpdateForm.update_validity_days = false
  batchUpdateForm.validity_days = 30
  batchUpdateForm.update_expires_at = false
  batchUpdateForm.expires_mode = 'clear'
  batchUpdateForm.expires_at_local = toDatetimeLocalInputValue(
    new Date(Date.now() + 24 * 60 * 60 * 1000)
  )
  batchUpdateForm.update_notes = false
  batchUpdateForm.notes = ''
  batchUpdateForm.update_group_id = false
  batchUpdateForm.group_id = null
}

const openBatchUpdateDialog = () => {
  if (selectedCount.value === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }
  resetBatchUpdateForm()
  showBatchUpdateDialog.value = true
}

const closeBatchUpdateDialog = () => {
  showBatchUpdateDialog.value = false
}

const buildBatchUpdateFields = (): BatchUpdateRedeemCodeFields | null => {
  const fields: BatchUpdateRedeemCodeFields = {}

  if (batchUpdateForm.update_status) {
    fields.status = batchUpdateForm.status
  }
  if (batchUpdateForm.update_type) {
    fields.type = batchUpdateForm.type
    if (batchUpdateForm.type !== 'invitation' && !batchUpdateForm.update_value) {
      appStore.showError(t('admin.redeem.batchTypeRequiresValue'))
      return null
    }
  }
  if (batchUpdateForm.update_value) fields.value = batchUpdateForm.value
  if (batchUpdateForm.update_max_uses) fields.max_uses = normalizedMaxUses(batchUpdateForm.max_uses)
  if (batchUpdateForm.update_validity_days) fields.validity_days = batchUpdateForm.validity_days
  if (batchUpdateForm.update_type && batchUpdateForm.type === 'subscription') {
    if (batchUpdateForm.group_id == null) {
      appStore.showError(t('admin.redeem.groupRequired'))
      return null
    }
    fields.group_id = Number(batchUpdateForm.group_id)
    fields.validity_days = Math.floor(batchUpdateForm.validity_days)
  }
  if (batchUpdateForm.update_type && batchUpdateForm.type === 'invitation') {
    fields.value = 0
    fields.group_id = null
  }
  if (batchUpdateForm.update_expires_at) {
    if (batchUpdateForm.expires_mode === 'clear') {
      fields.expires_at = null
    } else {
      const expiresAt = parseDateTimeLocalInput(batchUpdateForm.expires_at_local)
      if (expiresAt === null) {
        appStore.showError(t('admin.redeem.expiryDateRequired'))
        return null
      }
      fields.expires_at = new Date(expiresAt * 1000).toISOString()
    }
  }
  if (batchUpdateForm.update_notes) {
    fields.notes = batchUpdateForm.notes
  }
  if (batchUpdateForm.update_group_id) {
    fields.group_id =
      batchUpdateForm.group_id == null ? null : Number(batchUpdateForm.group_id)
  }

  return Object.keys(fields).length > 0 ? fields : null
}

const handleGenerateCodes = async () => {
  // 订阅类型必须选择分组
  if (generateForm.type === 'subscription' && !generateForm.group_id) {
    appStore.showError(t('admin.redeem.groupRequired'))
    return
  }

  const expiresInDays = getRedeemCodeExpiresInDays()
  if (expiresInDays === null) {
    appStore.showError(t('admin.redeem.expiryDateRequired'))
    return
  }

  generating.value = true
  try {
    const result = await adminAPI.redeem.generate(
      generateForm.count,
      generateForm.type,
      generateForm.value,
      generateForm.type === 'subscription' ? generateForm.group_id : undefined,
      generateForm.type === 'subscription' ? generateForm.validity_days : undefined,
      expiresInDays,
      normalizedMaxUses(generateForm.max_uses),
      generateForm.expiry_option === 'custom'
        ? new Date(parseDateTimeLocalInput(generateForm.custom_expires_at_local)! * 1000).toISOString()
        : undefined
    )
    showGenerateDialog.value = false
    generatedCodes.value = result
    showResultDialog.value = true
    // 重置表单
    generateForm.group_id = null
    generateForm.validity_days = 30
    generateForm.expiry_option = 'never'
    generateForm.custom_expires_at_local = ''
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToGenerate'))
    console.error('Error generating codes:', error)
  } finally {
    generating.value = false
  }
}

const copyToClipboard = async (text: string) => {
  const success = await clipboardCopy(text, t('admin.redeem.copied'))
  if (success) {
    copiedCode.value = text
    setTimeout(() => {
      copiedCode.value = null
    }, 2000)
  }
}

const handleExportCodes = async () => {
  try {
    const blob = await adminAPI.redeem.exportCodes(buildRedeemQueryFilters())

    // Create download link
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `redeem-codes-${new Date().toISOString().split('T')[0]}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)

    appStore.showSuccess(t('admin.redeem.codesExported'))
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToExport'))
    console.error('Error exporting codes:', error)
  }
}

const isSystemAdjustment = (code: RedeemCode) => code.type.startsWith('admin_')
const isRestrictedLedgerEntry = (code: RedeemCode) => isSystemAdjustment(code) || code.source === 'payment' || code.source === 'admin_adjustment'

const openEditDialog = (code: RedeemCode) => {
  editingCode.value = code
  editForm.code = code.code
  editForm.type = code.type as RedeemCodeType
  editForm.value = code.value
  editForm.max_uses = normalizedMaxUses(code.max_uses)
  editForm.expiry_option = code.expires_at ? 'custom' : 'never'
  editForm.validity_days = code.validity_days || 30
  editForm.group_id = code.group_id ?? null
  editForm.status = (['active', 'used', 'disabled', 'expired'].includes(code.status) ? code.status : 'unused') as typeof editForm.status
  editForm.expires_at_local = code.expires_at ? toDatetimeLocalInputValue(new Date(code.expires_at)) : ''
  editForm.notes = code.notes || ''
  showEditDialog.value = true
}

const closeEditDialog = () => {
  if (!savingEdit.value) showEditDialog.value = false
}

const normalizedMaxUses = (value: unknown, fallback = 1): number => {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? Math.max(0, Math.floor(parsed)) : fallback
}

const saveEditedCode = async () => {
  const original = editingCode.value
  if (!original) return
  const fields: UpdateRedeemCodeFields = {}
  const nextType = editForm.type
  const typeChanged = nextType !== original.type
  const nextValue = nextType === 'invitation' ? 0 : Number(editForm.value)

  if (editingSystemLedgerEntry.value) {
    if (editForm.notes !== (original.notes || '')) fields.notes = editForm.notes
  } else {
    if (!editingHasRedemptions.value && editForm.code !== original.code) fields.code = editForm.code
    if (typeChanged) fields.type = nextType
    if (typeChanged || nextValue !== original.value) fields.value = nextValue
    const originalMaxUses = normalizedMaxUses(original.max_uses)
    const nextMaxUses = normalizedMaxUses(editForm.max_uses, originalMaxUses)
    if (nextMaxUses !== originalMaxUses) fields.max_uses = nextMaxUses
    if (editForm.status !== original.status) fields.status = editForm.status
    if (editForm.notes !== (original.notes || '')) fields.notes = editForm.notes

    const nextGroup = nextType === 'subscription' ? editForm.group_id : null
    if (typeChanged || nextGroup !== (original.group_id ?? null)) fields.group_id = nextGroup
    if (nextType === 'subscription' && (typeChanged || editForm.validity_days !== original.validity_days)) {
      fields.validity_days = Math.floor(editForm.validity_days)
    }

    if (editForm.expiry_option === 'never') {
      if (original.expires_at) fields.expires_at = null
    } else if (editForm.expiry_option === 'custom') {
      const expirySeconds = editForm.expires_at_local ? parseDateTimeLocalInput(editForm.expires_at_local) : null
      if (expirySeconds == null) {
        appStore.showError(t('admin.redeem.expiryDateRequired'))
        return
      }
      const originalExpiryLocal = original.expires_at
        ? toDatetimeLocalInputValue(new Date(original.expires_at))
        : ''
      if (editForm.expires_at_local !== originalExpiryLocal) {
        fields.expires_at = new Date(expirySeconds * 1000).toISOString()
      }
    } else {
      const days = Number(editForm.expiry_option)
      fields.expires_at = new Date(Date.now() + days * 24 * 60 * 60 * 1000).toISOString()
    }
  }

  if (!Object.keys(fields).length) {
    appStore.showInfo(t('admin.redeem.noChanges'))
    return
  }

  savingEdit.value = true
  try {
    await adminAPI.redeem.update(original.id, fields)
    appStore.showSuccess(t('admin.redeem.editSuccess'))
    if (fields.type && fields.type !== original.type) {
      resetRedeemTypePages()
    }
    showEditDialog.value = false
    editingCode.value = null
    await loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.editFailed'))
  } finally {
    savingEdit.value = false
  }
}

const openBatchDeleteDialog = () => {
  if (!selectedCount.value) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }
  showBatchDeleteDialog.value = true
}

const closeRedemptionHistory = () => {
  historyRequestGeneration++
  showRedemptionHistory.value = false
  historyCode.value = null
  redemptionHistory.value = []
  historyLoading.value = false
}

const openRedemptionHistory = async (code: RedeemCode) => {
  historyRequestGeneration++
  historyCode.value = code
  redemptionHistory.value = []
  showRedemptionHistory.value = true
  await loadRedemptionHistory(1)
}

const loadRedemptionHistory = async (page: number) => {
  if (!historyCode.value) return
  const requestGeneration = ++historyRequestGeneration
  const requestedCodeID = historyCode.value.id
  historyLoading.value = true
  try {
    const result = await adminAPI.redeem.listRedemptions(requestedCodeID, page, historyPagination.page_size)
    if (requestGeneration !== historyRequestGeneration || historyCode.value?.id !== requestedCodeID) return
    redemptionHistory.value = result.items
    historyPagination.page = result.page
    historyPagination.page_size = result.page_size
    historyPagination.total = result.total
    historyPagination.pages = result.pages
  } catch (error: any) {
    if (requestGeneration === historyRequestGeneration) {
      appStore.showError(error.response?.data?.detail || t('admin.redeem.historyFailed'))
    }
  } finally {
    if (requestGeneration === historyRequestGeneration) historyLoading.value = false
  }
}

const handleDelete = (code: RedeemCode) => {
  deletingCode.value = code
  showDeleteDialog.value = true
}

const confirmDelete = async () => {
  if (!deletingCode.value) return

  try {
    await adminAPI.redeem.delete(deletingCode.value.id)
    appStore.showSuccess(t('admin.redeem.codeDeleted'))
    showDeleteDialog.value = false
    deletingCode.value = null
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToDelete'))
    console.error('Error deleting code:', error)
  }
}

const batchDeleteIds = async (ids: number[]) => {
  let deleted = 0
  const skipped: Array<{ id: number; reason: string }> = []
  for (let offset = 0; offset < ids.length; offset += 1000) {
    const result = await adminAPI.redeem.batchDelete(ids.slice(offset, offset + 1000))
    deleted += result.deleted
    skipped.push(...(result.skipped || []))
  }
  return { deleted, skipped }
}

const confirmBatchDelete = async () => {
  const ids = Array.from(selectedCodeIds.value)
  if (!ids.length) return
  batchDeleting.value = true
  try {
    const result = await batchDeleteIds(ids)
    appStore.showSuccess(t('admin.redeem.batchDeleteSuccess', { count: result.deleted }))
    if (result.skipped.length) appStore.showInfo(t('admin.redeem.deleteSkipped', { count: result.skipped.length }))
    showBatchDeleteDialog.value = false
    clearSelectedCodes()
    await loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToBatchDelete'))
  } finally {
    batchDeleting.value = false
  }
}

const confirmDeleteUnused = async () => {
  try {
    const ids = new Set<number>()
    for (const { value: type } of redeemTypeTabs.value) {
      for (const status of ['unused', 'active'] as const) {
        let page = 1
        let pages = 1
        do {
          const response = await adminAPI.redeem.list(page, 1000, {
            ...getRedeemTabFilters(type),
            status
          })
          for (const code of response.items) {
            if ((code.used_count ?? 0) === 0) ids.add(code.id)
          }
          pages = response.pages
          page += 1
        } while (page <= pages)
      }
    }
    if (!ids.size) {
      appStore.showInfo(t('admin.redeem.noUnusedCodes'))
      showDeleteUnusedDialog.value = false
      return
    }
    const result = await batchDeleteIds(Array.from(ids))
    appStore.showSuccess(t('admin.redeem.codesDeleted', { count: result.deleted }))
    if (result.skipped.length) appStore.showInfo(t('admin.redeem.deleteSkipped', { count: result.skipped.length }))
    showDeleteUnusedDialog.value = false
    await loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToDeleteUnused'))
    console.error('Error deleting unused codes:', error)
  }
}

const handleBatchUpdate = async () => {
  const ids = Array.from(selectedCodeIds.value)
  if (ids.length === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }

  const hasSelectedFields =
    batchUpdateForm.update_status || batchUpdateForm.update_type || batchUpdateForm.update_value ||
    batchUpdateForm.update_max_uses || batchUpdateForm.update_validity_days ||
    batchUpdateForm.update_expires_at || batchUpdateForm.update_notes || batchUpdateForm.update_group_id
  if (!hasSelectedFields) {
    appStore.showError(t('admin.redeem.noBatchFieldsSelected'))
    return
  }

  const fields = buildBatchUpdateFields()
  if (!fields) {
    return
  }

  batchUpdating.value = true
  try {
    const result = await adminAPI.redeem.batchUpdate(ids, fields)
    appStore.showSuccess(t('admin.redeem.batchUpdateSuccess', { count: result.updated }))
    showBatchUpdateDialog.value = false
    clearSelectedCodes()
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToBatchUpdate'))
    console.error('Error batch updating codes:', error)
  } finally {
    batchUpdating.value = false
  }
}

// 加载订阅类型分组
const loadSubscriptionGroups = async () => {
  try {
    const groups = await adminAPI.groups.getAll()
    subscriptionGroups.value = groups
  } catch (error) {
    console.error('Error loading subscription groups:', error)
  }
}

onMounted(() => {
  loadCodes()
  loadSubscriptionGroups()
})

onUnmounted(() => {
  clearTimeout(searchTimeout)
  abortController?.abort()
})
</script>
