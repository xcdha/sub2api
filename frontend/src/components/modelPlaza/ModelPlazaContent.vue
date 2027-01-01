<template>
  <div class="plaza-content space-y-5">
    <!-- 页头(独立形态下展示标题;后台形态 AppHeader 已有页面标题) -->
    <div v-if="!embedded">
      <div class="plaza-header">
        <div class="min-w-0">
          <span class="plaza-kicker">MODEL CATALOG</span>
          <h1 class="plaza-title">{{ t('modelPlaza.title') }}</h1>
          <p class="plaza-subtitle">{{ t('modelPlaza.description') }}</p>
        </div>
        <div v-if="response" class="plaza-stats">
          <div class="plaza-stat">
            <b>{{ stats.groups }}</b>
            <span>{{ t('modelPlaza.stats.groups') }}</span>
          </div>
          <div class="plaza-stat">
            <b>{{ stats.models }}</b>
            <span>{{ t('modelPlaza.stats.models') }}</span>
          </div>
          <div class="plaza-stat">
            <b>{{ stats.platforms }}</b>
            <span>{{ t('modelPlaza.stats.platforms') }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 全局价格说明(管理员配置,Markdown) -->
    <div
      v-if="descriptionHtml"
      class="plaza-description"
      v-html="descriptionHtml"
    ></div>

    <!-- 未登录提示 -->
    <p
      v-if="!isAuthenticated"
      class="plaza-anon-hint flex items-center gap-1.5 text-xs"
    >
      <Icon name="infoCircle" size="xs" class="h-3.5 w-3.5" />
      {{ t('modelPlaza.anonymousHint') }}
    </p>

    <!-- 加载/错误/空 -->
    <div v-if="loading" class="flex min-h-[240px] items-center justify-center">
      <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary-600/25 border-t-primary-600 dark:border-primary-400/25 dark:border-t-primary-400"></div>
    </div>
    <div
      v-else-if="error"
      class="rounded-2xl border border-red-200 bg-red-50 px-5 py-8 text-center text-sm text-red-600 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
    >
      {{ t('modelPlaza.loadFailed') }}
    </div>
    <template v-else>
      <!-- 筛选区:平台 → 分组 → 倍率 -->
      <PlazaFilterBar
        :platforms="platforms"
        :groups="groupOptions"
        :rates="rates"
        :platform="selectedPlatform"
        :group-id="selectedGroupId"
        :rate="selectedRate"
        :search="searchQuery"
        @update:platform="selectedPlatform = $event"
        @update:group-id="selectedGroupId = $event"
        @update:rate="selectedRate = $event"
        @update:search="searchQuery = $event"
      />

      <!-- 分组分节的模型清单(默认按生效倍率升序) -->
      <div v-if="filteredGroups.length > 0" class="space-y-5">
        <PlazaGroupSection v-for="g in filteredGroups" :key="g.id" :group="g" />
      </div>
      <div
        v-else
        class="plaza-empty"
      >
        {{ searchActive ? t('modelPlaza.noSearchResult') : t('modelPlaza.empty') }}
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import Icon from '@/components/icons/Icon.vue'
import PlazaFilterBar from './PlazaFilterBar.vue'
import PlazaGroupSection from './PlazaGroupSection.vue'
import type { ModelPlazaGroup, ModelPlazaResponse } from '@/api/modelPlaza'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{
  response: ModelPlazaResponse | null
  loading: boolean
  error?: boolean
  /** 后台内嵌形态(AppLayout 内):隐藏页头。 */
  embedded?: boolean
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)

const selectedPlatform = ref<string>('all')
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const searchQuery = ref('')

const searchActive = computed(() => searchQuery.value.trim() !== '')

const descriptionHtml = computed(() => {
  const md = props.response?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

/** 生效倍率 = 用户专属倍率 ?? 分组默认倍率。 */
function effectiveRate(g: ModelPlazaGroup): number {
  return g.user_rate_multiplier ?? g.rate_multiplier
}

const platforms = computed(() =>
  [...new Set((props.response?.groups ?? []).map((g) => g.platform).filter(Boolean))].sort()
)

const groupOptions = computed(() =>
  (props.response?.groups ?? []).map((g) => ({
    id: g.id,
    name: g.name,
    platform: g.platform,
    rate: effectiveRate(g)
  }))
)

/** 全量生效倍率;当前组合下不可用的项由 FilterBar 置灰而非隐藏。 */
const rates = computed(() =>
  [...new Set((props.response?.groups ?? []).map(effectiveRate))].sort((a, b) => a - b)
)

/** 数据刷新后选中的倍率可能不复存在,重置为全部。 */
watch(rates, (list) => {
  if (selectedRate.value !== 'all' && !list.includes(selectedRate.value)) {
    selectedRate.value = 'all'
  }
})

const filteredGroups = computed(() => {
  let groups = props.response?.groups ?? []
  if (selectedPlatform.value !== 'all') {
    groups = groups.filter((g) => g.platform === selectedPlatform.value)
  }
  if (selectedGroupId.value !== 'all') {
    groups = groups.filter((g) => g.id === selectedGroupId.value)
  }
  if (selectedRate.value !== 'all') {
    groups = groups.filter((g) => effectiveRate(g) === selectedRate.value)
  }
  // 模型名搜索:分组内只留命中的模型,整组无命中则隐藏该分组。
  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    groups = groups
      .map((g) => ({ ...g, models: g.models.filter((m) => m.name.toLowerCase().includes(q)) }))
      .filter((g) => g.models.length > 0)
  }
  // 专属倍率会改变生效值,不能只依赖后端按默认倍率的排序。
  return [...groups].sort(
    (a, b) => effectiveRate(a) - effectiveRate(b) || a.name.localeCompare(b.name)
  )
})

const stats = computed(() => {
  const groups = filteredGroups.value
  return {
    groups: groups.length,
    models: groups.reduce((sum, group) => sum + group.models.length, 0),
    platforms: new Set(groups.map((group) => group.platform).filter(Boolean)).size
  }
})
</script>

<style scoped>
.plaza-content {
  --plaza-p300: rgb(var(--c-primary-300, 94 234 212));
  --plaza-p400: rgb(var(--c-primary-400, 45 212 191));
  --plaza-p500: rgb(var(--c-primary-500, 20 184 166));
  --plaza-p600: rgb(var(--c-primary-600, 13 148 136));
  --plaza-text: #0b1220;
  --plaza-strong: #0f172a;
  --plaza-muted: #64748b;
  --plaza-border: rgba(15, 23, 42, .10);
  --plaza-card-bg: linear-gradient(155deg, rgba(255, 255, 255, .90), rgba(248, 250, 252, .74));
  --plaza-card-shadow: 0 20px 54px rgba(15, 23, 42, .06), inset 0 1px 0 rgba(255, 255, 255, .9);
  --plaza-desc-bg: linear-gradient(155deg, rgba(255, 255, 255, .88), rgba(248, 250, 252, .70));
  --plaza-title-gradient: linear-gradient(100deg, rgb(var(--c-primary-700, 15 118 110)) 0%, rgb(var(--c-primary-600, 13 148 136)) 52%, rgb(var(--c-primary-500, 20 184 166)) 100%);
  --plaza-chip-bg: rgba(15, 23, 42, .04);
  --plaza-chip-border: rgba(15, 23, 42, .08);
  color: var(--plaza-text);
}
:global(html.dark .plaza-content) {
  --plaza-text: #f8fafc;
  --plaza-strong: #f8fafc;
  --plaza-muted: #94a3b8;
  --plaza-border: rgba(148, 163, 184, .14);
  --plaza-card-bg: linear-gradient(155deg, rgba(15, 23, 42, .74), rgba(8, 13, 26, .60));
  --plaza-card-shadow: inset 0 1px 0 rgba(255, 255, 255, .045);
  --plaza-desc-bg: linear-gradient(155deg, rgba(15, 23, 42, .70), rgba(8, 13, 26, .56));
  --plaza-title-gradient: linear-gradient(100deg, var(--plaza-p300) 0%, var(--plaza-p400) 48%, var(--plaza-p500) 100%);
  --plaza-chip-bg: rgba(255, 255, 255, .04);
  --plaza-chip-border: rgba(255, 255, 255, .08);
}
.plaza-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; padding: 4px 2px 2px; }
.plaza-kicker { display: inline-flex; align-items: center; gap: 7px; font-size: 10px; font-weight: 700; letter-spacing: .18em; color: var(--plaza-p600); }
:global(html.dark .plaza-kicker) { color: var(--plaza-p300); }
.plaza-title { margin-top: 8px; font-size: clamp(1.75rem, 3vw, 2.4rem); line-height: 1.1; font-weight: 800; letter-spacing: -.04em; width: fit-content; background: var(--plaza-title-gradient); -webkit-background-clip: text; background-clip: text; color: transparent; }
.plaza-subtitle { margin-top: 8px; max-width: 720px; font-size: 13px; line-height: 1.7; color: var(--plaza-muted); }
.plaza-stats { display: flex; flex-wrap: wrap; gap: 8px; }
.plaza-stat {
  display: flex;
  min-width: 72px;
  flex-direction: column;
  gap: 2px;
  border-radius: 14px;
  border: 1px solid var(--plaza-border);
  background: var(--plaza-card-bg);
  box-shadow: var(--plaza-card-shadow);
  backdrop-filter: blur(12px);
  padding: 9px 12px;
}
.plaza-stat b { font-size: 16px; line-height: 1.1; font-weight: 800; color: var(--plaza-strong); font-variant-numeric: tabular-nums; }
.plaza-stat span { font-size: 9px; font-weight: 600; letter-spacing: .08em; text-transform: uppercase; color: var(--plaza-muted); }
.plaza-desc { line-height: 1.7; }

.plaza-description {
  position: relative;
  overflow: hidden;
  border-radius: 22px;
  border: 1px solid var(--plaza-border);
  background: var(--plaza-desc-bg);
  box-shadow: var(--plaza-card-shadow);
  backdrop-filter: blur(16px);
  padding: 18px 20px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--plaza-muted);
  overflow-wrap: anywhere;
}
.plaza-description::before {
  content: "";
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: radial-gradient(circle at 100% 0%, color-mix(in srgb, var(--plaza-p500) 10%, transparent), transparent 42%);
}
.plaza-description :deep(h1),
.plaza-description :deep(h2),
.plaza-description :deep(h3) { @apply mb-2 mt-3 font-semibold first:mt-0; color: var(--plaza-strong); }
.plaza-description :deep(p) { @apply mb-2 last:mb-0; color: var(--plaza-muted); }
.plaza-description :deep(a) { color: var(--plaza-p600); text-decoration: underline; text-underline-offset: 4px; }
:global(html.dark .plaza-description) :deep(a) { color: var(--plaza-p300); }
.plaza-description :deep(ul) { @apply mb-2 list-disc pl-5; }
.plaza-description :deep(ol) { @apply mb-2 list-decimal pl-5; }
.plaza-description :deep(li) { @apply mb-0.5; color: var(--plaza-muted); }
.plaza-description :deep(code) { border-radius: 6px; background: var(--plaza-chip-bg); padding: 2px 6px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; color: var(--plaza-strong); }
.plaza-description :deep(blockquote) { margin: 8px 0; border-left: 3px solid color-mix(in srgb, var(--plaza-p500) 42%, transparent); padding-left: 12px; color: var(--plaza-muted); }
.plaza-anon-hint { color: var(--plaza-muted); }
@media (max-width: 720px) {
  .plaza-header { align-items: flex-start; flex-direction: column; }
  .plaza-stats { width: 100%; }
  .plaza-stat { flex: 1; min-width: 0; }
}
.plaza-empty { border-radius: 22px; border: 1px dashed var(--plaza-border); background: var(--plaza-card-bg); padding: 48px 20px; text-align: center; font-size: 13px; color: var(--plaza-muted); }
</style>
