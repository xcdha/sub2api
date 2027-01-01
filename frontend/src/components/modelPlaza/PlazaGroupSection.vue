<template>
  <section
    class="plaza-group-card overflow-hidden border"
    :class="[platformBorderStrongClass(group.platform)]"
  >
    <!-- 分组头部:名称/平台/倍率徽章/专属/订阅徽章 + 描述 -->
    <header class="plaza-group-head px-5 py-4">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
        <GroupBadge
          :name="group.name"
          :platform="group.platform as GroupPlatform"
          :subscription-type="(group.subscription_type || 'standard') as SubscriptionType"
          :rate-multiplier="group.rate_multiplier"
          :user-rate-multiplier="group.user_rate_multiplier ?? null"
          :peak-rate-enabled="group.peak_rate_enabled"
          :peak-start="group.peak_start"
          :peak-end="group.peak_end"
          :peak-rate-multiplier="group.peak_rate_multiplier"
          always-show-rate
        />
        <span
          v-if="group.is_exclusive"
          class="inline-flex items-center gap-1 rounded-md bg-purple-50 px-2 py-0.5 text-xs font-medium text-purple-600 dark:bg-purple-900/20 dark:text-purple-400"
        >
          <Icon name="shield" size="xs" class="h-3 w-3" />
          {{ t('modelPlaza.badges.exclusive') }}
        </span>
        <span
          v-if="group.subscription_type === 'subscription'"
          class="inline-flex items-center rounded-md bg-violet-50 px-2 py-0.5 text-xs font-medium text-violet-600 dark:bg-violet-900/20 dark:text-violet-400"
        >
          {{ t('modelPlaza.badges.subscription') }}
        </span>
          </div>
          <p v-if="group.description" class="mt-2 text-sm text-gray-500 dark:text-dark-400">
            {{ group.description }}
          </p>
          <p
            v-if="peakNote"
            class="mt-1.5 inline-flex items-center gap-1 text-xs text-amber-600 dark:text-amber-400"
          >
            <Icon name="clock" size="xs" class="h-3 w-3" />
            {{ peakNote }}
          </p>
          <p
            v-if="longContextNote"
            class="mt-1.5 flex items-center gap-1 text-xs text-gray-500 dark:text-dark-400"
          >
            <Icon name="infoCircle" size="xs" class="h-3 w-3" />
            {{ longContextNote }}
          </p>
        </div>
        <div class="plaza-group-tools">
          <span class="plaza-model-count">{{ t('modelPlaza.modelsCount', { count: group.models.length }) }}</span>
          <button
            type="button"
            class="plaza-collapse-btn"
            :title="expanded ? t('modelPlaza.collapse') : t('modelPlaza.expand')"
            :aria-label="expanded ? t('modelPlaza.collapse') : t('modelPlaza.expand')"
            :aria-expanded="expanded"
            @click="expanded = !expanded"
          >
            <Icon name="chevronDown" size="sm" class="h-4 w-4 transition-transform" :class="expanded ? 'rotate-180' : ''" />
          </button>
        </div>
      </div>
    </header>

    <!-- 模型价格表:整行(含 hover 底色/分区底色)顶到卡片边缘,左右留白由表格首列/末列的 padding 提供 -->
    <div v-show="expanded" class="plaza-group-body">
      <PlazaModelPricingTable
        v-if="group.models.length > 0"
        :models="group.models"
        :platform="group.platform"
        :rate-multiplier="group.rate_multiplier"
        :user-rate-multiplier="group.user_rate_multiplier ?? null"
        :image-rate-independent="group.image_rate_independent"
        :image-rate-multiplier="group.image_rate_multiplier"
        :video-rate-independent="group.video_rate_independent"
        :video-rate-multiplier="group.video_rate_multiplier"
        :peak-window="peakWindow"
        :peak-rate-multiplier="group.peak_rate_multiplier"
      />
      <p v-else class="px-5 py-4 text-center text-sm text-gray-400 dark:text-dark-500">
        {{ t('modelPlaza.detail.noModels') }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import type { GroupPlatform, SubscriptionType } from '@/types'
import { platformBorderStrongClass } from '@/utils/platformColors'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { useAppStore } from '@/stores/app'

const props = defineProps<{
  group: ModelPlazaGroup
}>()

const { t } = useI18n()
const appStore = useAppStore()
const expanded = ref(true)

/** 高峰窗口描述(含倍率与服务器时区标注);分组未启用高峰为空串。 */
const peakWindow = computed(() => {
  if (!hasPeakRate(props.group)) return ''
  return formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakNote = computed(() => {
  if (!peakWindow.value) return ''
  return t('modelPlaza.detail.peakNote', {
    window: peakWindow.value,
    multiplier: props.group.peak_rate_multiplier
  })
})

/**
 * 分组关闭了长上下文阶梯、但组内有模型官方带阶梯时提示:实付列只展示基础档,
 * 官方阶梯仅供参考。字段缺失(旧后端)不提示。
 */
const longContextNote = computed(() => {
  if (props.group.long_context_pricing_enabled !== false) return ''
  const hasOfficialLadder = props.group.models.some(
    (m) => (m.official_pricing?.intervals?.length ?? 0) > 1
  )
  return hasOfficialLadder ? t('modelPlaza.detail.longContextDisabledNote') : ''
})
</script>

<style scoped>
.plaza-group-card {
  position: relative;
  border-radius: 24px;
  background: var(--plaza-card-bg, linear-gradient(155deg, rgba(255, 255, 255, .90), rgba(248, 250, 252, .74)));
  box-shadow: var(--plaza-card-shadow, 0 20px 54px rgba(15, 23, 42, .06));
  backdrop-filter: blur(16px);
  transition: background .25s ease, box-shadow .25s ease;
}
.plaza-group-card::before {
  content: "";
  position: absolute;
  inset: 0 0 auto 0;
  height: 2px;
  pointer-events: none;
  background: linear-gradient(90deg, transparent, var(--plaza-p500, rgb(var(--c-primary-500, 20 184 166))) 28%, var(--plaza-p400, rgb(var(--c-primary-400, 45 212 191))) 72%, transparent);
  opacity: .55;
}
.plaza-group-head { position: relative; z-index: 1; }
.plaza-group-tools { display: flex; flex-shrink: 0; align-items: center; gap: 6px; }
.plaza-model-count {
  display: inline-flex;
  height: 30px;
  align-items: center;
  border-radius: 999px;
  border: 1px solid var(--plaza-chip-border, rgba(15, 23, 42, .08));
  background: var(--plaza-chip-bg, rgba(15, 23, 42, .04));
  padding: 0 10px;
  font-size: 10px;
  font-weight: 600;
  color: var(--plaza-muted, #64748b);
  white-space: nowrap;
}
.plaza-collapse-btn {
  display: inline-flex;
  width: 30px;
  height: 30px;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  border: 1px solid var(--plaza-chip-border, rgba(15, 23, 42, .08));
  background: var(--plaza-chip-bg, rgba(15, 23, 42, .04));
  color: var(--plaza-muted, #64748b);
  transition: .2s;
}
.plaza-collapse-btn:hover {
  border-color: color-mix(in srgb, var(--plaza-p500, rgb(var(--c-primary-500, 20 184 166))) 36%, transparent);
  background: color-mix(in srgb, var(--plaza-p500, rgb(var(--c-primary-500, 20 184 166))) 9%, transparent);
  color: var(--plaza-strong, #0f172a);
}
.plaza-group-body :deep(thead tr) {
  background: color-mix(in srgb, var(--plaza-p500, rgb(var(--c-primary-500, 20 184 166))) 4%, transparent);
}
.plaza-group-body :deep(tbody tr:hover) {
  background: color-mix(in srgb, var(--plaza-p500, rgb(var(--c-primary-500, 20 184 166))) 5%, transparent);
}
.plaza-group-card:hover {
  box-shadow: 0 24px 60px rgba(15, 23, 42, .09), inset 0 1px 0 rgba(255, 255, 255, .9);
}
:global(html.dark .plaza-group-card:hover) {
  box-shadow: 0 24px 70px rgba(0, 0, 0, .35), inset 0 1px 0 rgba(255, 255, 255, .06);
}
.plaza-group-head {
  border-bottom: 1px solid var(--plaza-border, rgba(15, 23, 42, .10));
  background: linear-gradient(180deg, color-mix(in srgb, var(--plaza-p500, rgb(var(--c-primary-500, 20 184 166))) 5%, transparent), transparent);
}
</style>
