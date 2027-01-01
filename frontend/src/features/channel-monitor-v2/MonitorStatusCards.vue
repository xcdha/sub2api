<template>
  <div class="kd-wrap">
    <div class="kd-controls">
      <div class="kd-filter-row" role="tablist" :aria-label="t('channelMonitorV2.filters.platform')">
        <button
          v-for="item in categoryTabs"
          :key="item.value"
          type="button"
          class="kd-filter-btn"
          :class="{ active: selectedCategory === item.value }"
          :disabled="loading"
          @click="selectedCategory = item.value"
        >
          {{ item.label }}
          <span>{{ item.count }}</span>
        </button>
      </div>
      <div class="kd-control-right">
        <span class="kd-passive-note">{{ t('channelMonitorV2.cards.passive') }}</span>
        <span class="kd-overall" :class="degraded ? 'degraded' : 'ok'">
          <i></i>
          {{ degraded ? t('channelMonitorV2.cards.overallDegraded') : t('channelMonitorV2.cards.overallOk') }}
        </span>
      </div>
    </div>

    <div v-if="loading && !items.length" class="kd-grid" aria-hidden="true">
      <article v-for="i in 6" :key="i" class="kd-card kd-skeleton">
        <div class="kd-skeleton-line w-1/2"></div>
        <div class="kd-skeleton-line w-1/3"></div>
        <div class="kd-skeleton-metrics"><i></i><i></i></div>
        <div class="kd-skeleton-line w-2/3"></div>
      </article>
    </div>

    <div v-else-if="!filteredItems.length" class="kd-empty">
      <Icon name="inbox" size="xl" class="h-10 w-10" />
      <h3>{{ t('channelMonitorV2.cards.noMonitor') }}</h3>
      <p>{{ t('channelMonitorV2.cards.noMonitorHint') }}</p>
    </div>

    <div v-else class="kd-grid">
      <article
        v-for="row in filteredItems"
        :key="rowKey(row)"
        class="kd-card"
        :class="{ problem: stateOf(row) === 'critical' }"
      >
        <div class="kd-card-head">
          <div class="kd-identity">
            <span class="kd-provider" :class="brandOf(row)">
              <PlatformIcon :platform="row.platform as GroupPlatform" size="sm" />
            </span>
            <div class="min-w-0 flex-1">
              <h2 :title="titleOf(row)">{{ titleOf(row) }}</h2>
              <p>
                <span>{{ platformLabel(row) }}</span>
                <code v-if="row.model">{{ row.model === '__other__' ? t('channelMonitorV2.otherModels') : row.model }}</code>
                <code v-else>{{ groupRateText(row) }}</code>
              </p>
            </div>
          </div>
          <div class="kd-status-stack">
            <b class="kd-status" :class="statusClass(row)">{{ statusLabel(row) }}</b>
            <span v-if="rateOf(row) != null" class="kd-rate-badge">
              {{ t('channelMonitorV2.cards.liveRate') }}
              <strong>{{ Number(rateOf(row)).toFixed(2) }}x</strong>
            </span>
          </div>
        </div>

        <div class="kd-metrics">
          <div>
            <span><Icon name="clock" size="xs" />{{ t('channelMonitorV2.metrics.ttftP50') }}</span>
            <strong>
              {{ ttftText(row) }}
              <small v-if="ttftValue(row) != null">ms</small>
            </strong>
          </div>
          <div>
            <span><Icon name="chart" size="xs" />{{ t('channelMonitorV2.cards.sample') }}</span>
            <strong>
              {{ sampleCount(row) }}
              <small v-if="sampleCount(row) != null">{{ t('channelMonitorV2.cards.sampleUnit') }}</small>
            </strong>
          </div>
        </div>

        <div class="kd-availability">
          <span>{{ t('channelMonitorV2.cards.availability') }} · {{ rangeLabel }}</span>
          <strong :class="'text-' + statusClass(row)">
            {{ availabilityText(row) }}<small>%</small>
          </strong>
        </div>

        <div class="kd-timeline">
          <div class="kd-timeline-head">
            <span>{{ t('channelMonitorV2.cards.requests', { count: sampleCount(row) ?? 0 }) }}</span>
            <span>{{ updatedText(row) }}</span>
          </div>
          <div class="kd-bars" :aria-label="t('channelMonitorV2.cards.recent')">
            <i
              v-for="(bar, idx) in timelineBars(row)"
              :key="idx"
              :class="bar.className"
              :title="bar.title"
            ></i>
          </div>
          <div class="kd-past-now">
            <span>{{ t('channelMonitorV2.cards.past') }}</span>
            <span>{{ t('channelMonitorV2.cards.now') }}</span>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'
import type {
  HealthState,
  MonitorCoverage,
  MonitorMatrixRow,
} from '@/api/channelMonitorV2'

const props = withDefaults(defineProps<{
  items: MonitorMatrixRow[]
  coverage?: MonitorCoverage | null
  loading: boolean
  rangeLabel?: string
  groupRates?: Record<number, number>
}>(), {
  coverage: null,
  rangeLabel: '7d',
  groupRates: () => ({}),
})

const { t, locale } = useI18n()
const selectedCategory = ref<string>('all')

type PlatformCategory = 'claude' | 'gpt' | 'gemini' | 'grok' | 'domestic' | 'other'

const categories: Array<{ value: string; labelKey: string }> = [
  { value: 'all', labelKey: 'channelMonitorV2.cards.all' },
  { value: 'claude', labelKey: 'channelMonitorV2.cards.platforms.claude' },
  { value: 'gpt', labelKey: 'channelMonitorV2.cards.platforms.gpt' },
  { value: 'gemini', labelKey: 'channelMonitorV2.cards.platforms.gemini' },
  { value: 'grok', labelKey: 'channelMonitorV2.cards.platforms.grok' },
  { value: 'domestic', labelKey: 'channelMonitorV2.cards.platforms.domestic' },
  { value: 'other', labelKey: 'channelMonitorV2.cards.platforms.other' },
]

function brandOf(row: MonitorMatrixRow): PlatformCategory {
  const p = (row.platform || '').toLowerCase()
  const name = `${row.group_name || ''} ${row.model || ''}`.toLowerCase()
  if (p === 'anthropic' || p === 'claude' || name.includes('claude')) return 'claude'
  if (p === 'openai' || p === 'gpt' || name.includes('gpt') || name.includes('codex')) return 'gpt'
  if (p === 'gemini' || p === 'antigravity' || name.includes('gemini')) return 'gemini'
  if (p === 'grok' || name.includes('grok')) return 'grok'
  if (['deepseek', 'glm', 'zhipu', 'kimi', 'moonshot', 'qwen', 'domestic'].includes(p) ||
    /deepseek|glm|kimi|qwen|通义|智谱|国产/.test(name)) return 'domestic'
  return 'other'
}

const categoryTabs = computed(() =>
  categories.map((cat) => ({
    value: cat.value,
    label: t(cat.labelKey),
    count: cat.value === 'all'
      ? props.items.length
      : props.items.filter((row) => brandOf(row) === cat.value).length,
  }))
)

const filteredItems = computed(() => {
  if (selectedCategory.value === 'all') return props.items
  return props.items.filter((row) => brandOf(row) === selectedCategory.value)
})

const degraded = computed(() =>
  props.items.some((row) => {
    const state = stateOf(row)
    return state === 'warning' || state === 'critical'
  })
)

function stateOf(row: MonitorMatrixRow): HealthState {
  return (row.health?.overall || 'unknown') as HealthState
}

function statusLabel(row: MonitorMatrixRow): string {
  return t(`channelMonitorV2.cards.health.${stateOf(row)}`)
}

function statusClass(row: MonitorMatrixRow): string {
  const state = stateOf(row)
  if (state === 'healthy') return 'good'
  if (state === 'warning') return 'warn'
  if (state === 'critical') return 'bad'
  return 'unknown'
}

function titleOf(row: MonitorMatrixRow): string {
  return row.group_name || `渠道 #${row.group_id ?? '-'}`
}

function platformLabel(row: MonitorMatrixRow): string {
  const brand = brandOf(row)
  return t(`channelMonitorV2.cards.platforms.${brand}`)
}

function groupRateText(row: MonitorMatrixRow): string {
  const rate = rateOf(row)
  if (rate == null) return row.platform || '-'
  return `${t('channelMonitorV2.cards.groupRate')} ${Number(rate).toFixed(2)}x`
}

function rateOf(row: MonitorMatrixRow): number | null {
  if (row.group_id == null) return null
  const rate = props.groupRates?.[row.group_id]
  return typeof rate === 'number' && Number.isFinite(rate) ? rate : null
}

function ttftValue(row: MonitorMatrixRow): number | null {
  const value = row.metrics?.ttft?.p50_ms
  return typeof value === 'number' && Number.isFinite(value) ? value : null
}

function ttftText(row: MonitorMatrixRow): string {
  const value = ttftValue(row)
  return value == null ? '—' : String(Math.round(value))
}

function sampleCount(row: MonitorMatrixRow): number | null {
  const metric = row.metrics
  if (!metric) return null
  const count = metric.request_count ?? (metric.success_requests || 0) + (metric.error_requests || 0)
  return Number.isFinite(count) ? count : null
}

function availability(row: MonitorMatrixRow): number {
  const metric = row.metrics
  if (!metric) return 0
  const count = sampleCount(row) ?? 0
  if (count <= 0 && stateOf(row) === 'unknown') return 0
  return Math.max(0, Math.min(100, (1 - (metric.error_rate || 0)) * 100))
}

function availabilityText(row: MonitorMatrixRow): string {
  return availability(row).toFixed(2)
}

function rowKey(row: MonitorMatrixRow): string {
  return `${row.platform}-${row.group_id ?? 0}-${row.model || ''}`
}

function formatTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat(locale.value || undefined, {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(date)
}

function updatedText(row: MonitorMatrixRow): string {
  const lastBucket = row.buckets?.length ? row.buckets[row.buckets.length - 1]?.bucket_start : null
  return t('channelMonitorV2.cards.updated', {
    time: formatTime(lastBucket || props.coverage?.data_through),
  })
}

type TimelineBar = { className: string; title: string }

function timelineBars(row: MonitorMatrixRow): TimelineBar[] {
  const buckets = (row.buckets || []).slice(-60)
  const bars: TimelineBar[] = []
  const padding = Math.max(0, 60 - buckets.length)
  for (let i = 0; i < padding; i += 1) {
    bars.push({ className: 'empty', title: t('channelMonitorV2.cards.noSamples') })
  }
  for (const bucket of buckets) {
    const state = (bucket.health?.overall || 'unknown') as HealthState
    const className = state === 'healthy'
      ? 'good'
      : state === 'warning'
        ? 'warn'
        : state === 'critical'
          ? 'bad'
          : 'unknown'
    bars.push({
      className,
      title: `${t(`channelMonitorV2.cards.health.${state}`)} · ${formatTime(bucket.bucket_start)}`,
    })
  }
  return bars
}
</script>

<style scoped>
.kd-wrap {
  --kd-text: #15243a;
  --kd-strong: #0f172a;
  --kd-muted: #748297;
  --kd-border: #e0eaed;
  --kd-card: rgba(255, 255, 255, .86);
  --kd-card-hover: #ffffff;
  --kd-soft: #fbfdfd;
  --kd-chip: #f4f7f8;
  --kd-chip-active-bg: #e5f8f5;
  --kd-chip-active-text: #087e79;
  --kd-chip-active-border: #8ddbd4;
  --kd-primary: rgb(var(--c-primary-500, 20 184 166));
  --kd-primary-soft: rgb(var(--c-primary-50, 240 253 250));
  color: var(--kd-text);
  font-family: Inter, "PingFang SC", "Microsoft YaHei", ui-sans-serif, system-ui, sans-serif;
}
:global(html.dark .kd-wrap) {
  --kd-text: #e2e8f0;
  --kd-strong: #f8fafc;
  --kd-muted: #94a3b8;
  --kd-border: rgba(148, 163, 184, .16);
  --kd-card: rgba(15, 23, 42, .82);
  --kd-card-hover: rgba(15, 23, 42, .95);
  --kd-soft: rgba(15, 23, 42, .55);
  --kd-chip: rgba(255, 255, 255, .05);
  --kd-chip-active-bg: color-mix(in srgb, var(--kd-primary) 16%, transparent);
  --kd-chip-active-text: rgb(var(--c-primary-300, 94 234 212));
  --kd-chip-active-border: color-mix(in srgb, var(--kd-primary) 40%, transparent);
  --kd-primary-soft: color-mix(in srgb, var(--kd-primary) 12%, transparent);
}

.kd-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
  padding: 10px 12px;
  border: 1px solid var(--kd-border);
  border-radius: 12px;
  background: var(--kd-card);
  backdrop-filter: blur(8px);
}
.kd-filter-row {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
  padding: 1px;
  scrollbar-width: none;
}
.kd-filter-row::-webkit-scrollbar { display: none; }
.kd-filter-btn {
  display: inline-flex;
  min-height: 34px;
  flex: none;
  align-items: center;
  gap: 4px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--kd-chip);
  padding: 7px 10px;
  color: var(--kd-muted);
  font-size: 13px;
  white-space: nowrap;
  cursor: pointer;
  transition: .18s;
}
.kd-filter-btn:hover { background: color-mix(in srgb, var(--kd-primary) 10%, var(--kd-chip)); }
.kd-filter-btn.active {
  border-color: var(--kd-chip-active-border);
  background: var(--kd-chip-active-bg);
  color: var(--kd-chip-active-text);
  font-weight: 700;
}
.kd-filter-btn span {
  display: inline-grid;
  min-width: 18px;
  height: 18px;
  place-items: center;
  border-radius: 999px;
  background: color-mix(in srgb, var(--kd-primary) 12%, transparent);
  font-size: 10px;
  line-height: 1;
}
.kd-control-right { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 10px; }
.kd-passive-note { color: var(--kd-muted); font-size: 12px; }
.kd-overall {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border-radius: 999px;
  padding: 5px 9px;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .08em;
}
.kd-overall i { width: 7px; height: 7px; border-radius: 999px; background: currentColor; }
.kd-overall.ok { color: #158557; background: #d9f8e8; }
.kd-overall.degraded { color: #b35b12; background: #fff0bd; }
:global(html.dark .kd-overall.ok) { color: #6ee7b7; background: rgba(16, 185, 129, .14); }
:global(html.dark .kd-overall.degraded) { color: #fcd34d; background: rgba(245, 158, 11, .14); }

.kd-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 18px;
}
.kd-card {
  min-width: 0;
  padding: 18px 18px 15px;
  border: 1px solid var(--kd-border);
  border-radius: 14px;
  background: var(--kd-card);
  box-shadow: 0 4px 13px rgba(39, 76, 90, .07);
  backdrop-filter: blur(7px);
  transition: transform .18s ease, box-shadow .18s ease, border-color .18s ease, background-color .18s ease;
}
.kd-card:hover {
  transform: translateY(-3px);
  border-color: color-mix(in srgb, var(--kd-primary) 28%, var(--kd-border));
  background: var(--kd-card-hover);
  box-shadow: 0 11px 24px rgba(39, 76, 90, .13);
}
.kd-card.problem { border-color: color-mix(in srgb, #ef4444 24%, var(--kd-border)); }
.kd-card-head { display: flex; min-width: 0; min-height: 64px; align-items: flex-start; justify-content: space-between; gap: 10px; }
.kd-identity { display: flex; min-width: 0; flex: 1; gap: 10px; overflow: hidden; }
.kd-provider {
  display: grid;
  width: 39px;
  height: 39px;
  flex: none;
  place-items: center;
  overflow: hidden;
  border-radius: 10px;
  color: #168d88;
  background: #e7f8f2;
}
.kd-provider.claude { color: #c05726; background: #fff0e2; }
.kd-provider.gpt { color: #168d88; background: #e7f8f2; }
.kd-provider.gemini { color: #237aca; background: #eef6ff; }
.kd-provider.grok { color: #566176; background: #eef0f5; }
.kd-provider.domestic { color: #9c5b16; background: #fff3dc; }
.kd-provider.other { color: #6e62ac; background: #f1efff; }
:global(html.dark .kd-provider) { background: color-mix(in srgb, currentColor 14%, transparent); }
.kd-identity h2 {
  max-width: 100%;
  margin: 1px 0 4px;
  overflow: hidden;
  color: var(--kd-strong);
  font-size: 15px;
  font-weight: 700;
  line-height: 1.25;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.kd-identity p { display: flex; min-width: 0; align-items: center; gap: 6px; margin: 0; color: var(--kd-muted); font-size: 12px; }
.kd-identity p span { border-radius: 6px; background: color-mix(in srgb, var(--kd-primary) 10%, transparent); padding: 2px 6px; color: var(--kd-primary); white-space: nowrap; }
.kd-identity code { overflow: hidden; color: var(--kd-muted); font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }
.kd-status-stack { display: flex; flex: none; flex-direction: column; align-items: flex-end; gap: 6px; }
.kd-status { display: inline-flex; align-items: center; border-radius: 999px; padding: 5px 9px; font-size: 12px; white-space: nowrap; }
.kd-status.good { color: #158557; background: #d9f8e8; }
.kd-status.warn { color: #b35b12; background: #fff0bd; }
.kd-status.bad { color: #111827; background: #f3f4f6; }
.kd-status.unknown { color: #64748b; background: #e2e8f0; }
:global(html.dark .kd-status.good) { color: #6ee7b7; background: rgba(16, 185, 129, .16); }
:global(html.dark .kd-status.warn) { color: #fcd34d; background: rgba(245, 158, 11, .16); }
:global(html.dark .kd-status.bad) { color: #fca5a5; background: rgba(239, 68, 68, .16); }
:global(html.dark .kd-status.unknown) { color: #cbd5e1; background: rgba(148, 163, 184, .16); }
.kd-rate-badge {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
  border: 1px solid var(--kd-border);
  border-radius: 7px;
  background: var(--kd-soft);
  padding: 4px 7px;
  color: var(--kd-muted);
  font-size: 10px;
  white-space: nowrap;
}
.kd-rate-badge strong { color: var(--kd-primary); font-size: 14px; }

.kd-metrics { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-top: 13px; }
.kd-metrics > div { min-width: 0; min-height: 72px; border: 1px solid color-mix(in srgb, var(--kd-border) 72%, transparent); border-radius: 10px; background: color-mix(in srgb, var(--kd-soft) 72%, transparent); padding: 10px 11px; }
.kd-metrics span { display: flex; align-items: center; gap: 5px; color: var(--kd-muted); font-size: 11px; font-weight: 600; }
.kd-metrics strong { display: block; margin-top: 7px; color: var(--kd-strong); font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 19px; font-weight: 700; line-height: 1; }
.kd-metrics small { margin-left: 3px; color: var(--kd-muted); font-family: inherit; font-size: 10px; font-weight: 500; }

.kd-availability { display: flex; align-items: flex-end; justify-content: space-between; margin-top: 13px; border-bottom: 1px solid var(--kd-border); padding: 13px 0 14px; color: var(--kd-muted); font-size: 12px; }
.kd-availability strong { color: #20b929; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 32px; line-height: .9; letter-spacing: 0; }
.kd-availability strong.text-warn { color: #d97706; }
.kd-availability strong.text-bad { color: #dc2626; }
.kd-availability strong.text-unknown { color: #94a3b8; }
.kd-availability small { margin-left: 2px; font-size: 14px; }

.kd-timeline { padding-top: 12px; }
.kd-timeline-head { display: flex; justify-content: space-between; gap: 8px; color: var(--kd-muted); font-size: 11px; font-weight: 600; }
.kd-bars { display: grid; grid-template-columns: repeat(60, minmax(2px, 1fr)); align-items: end; gap: 2px; height: 31px; margin-top: 5px; overflow: hidden; }
.kd-bars i { display: block; width: 100%; min-width: 0; height: 24px; border-radius: 3px; background: #20bc7b; }
.kd-bars i.warn { height: 18px; background: #f5a323; }
.kd-bars i.bad { height: 13px; background: #eb4c54; }
.kd-bars i.unknown { height: 13px; background: #cbd5e1; }
.kd-bars i.empty { height: 8px; background: color-mix(in srgb, var(--kd-border) 55%, transparent); }
:global(html.dark .kd-bars i.unknown) { background: #475569; }
.kd-past-now { display: flex; justify-content: space-between; margin-top: 3px; color: var(--kd-muted); font-size: 10px; letter-spacing: .08em; opacity: .8; }

.kd-empty { display: flex; min-height: 260px; flex-direction: column; align-items: center; justify-content: center; color: var(--kd-muted); text-align: center; }
.kd-empty h3 { margin: 14px 0 6px; color: var(--kd-strong); font-size: 16px; font-weight: 700; }
.kd-empty p { margin: 0; font-size: 12px; }

.kd-skeleton .kd-skeleton-line,
.kd-skeleton .kd-skeleton-metrics i {
  height: 12px;
  border-radius: 999px;
  background: var(--kd-chip);
  animation: kd-pulse 1.5s ease-in-out infinite;
}
.kd-skeleton-line { margin-bottom: 10px; }
.kd-skeleton-metrics { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin: 18px 0; }
.kd-skeleton-metrics i { display: block; height: 64px; border-radius: 10px; }
@keyframes kd-pulse { 50% { opacity: .45; } }

@media (max-width: 800px) {
  .kd-grid { grid-template-columns: 1fr; gap: 12px; }
  .kd-card { padding: 17px; }
  .kd-controls { align-items: flex-start; }
  .kd-control-right { justify-content: flex-start; }
}
@media (prefers-reduced-motion: reduce) {
  .kd-card { transition: none; }
  .kd-card:hover { transform: none; }
}
</style>
