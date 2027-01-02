<template>
  <AppLayout>
    <div class="pelican-page space-y-6 pb-10">
      <header class="pelican-hero">
        <div class="min-w-0">
          <span class="pelican-kicker">PELICAN INTELLIGENCE</span>
          <h1>鹈鹕测智</h1>
          <p>同一道题，不同模型。看一只鹈鹕如何骑上自行车。</p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button type="button" class="pelican-btn pelican-primary" @click="openSelfDialog">
            发起自测
          </button>
          <select v-model="selectedGroup" class="pelican-select">
            <option value="">全部分组</option>
            <option v-for="g in groupOptions" :key="g" :value="g">{{ g }}</option>
          </select>
          <select v-model="selectedModel" class="pelican-select">
            <option value="">全部模型</option>
            <option v-for="m in modelOptions" :key="m" :value="m">{{ m }}</option>
          </select>
          <button type="button" class="pelican-btn" :disabled="loading" @click="load">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            刷新
          </button>
        </div>
      </header>

      <section v-if="selfTests.length" class="pelican-self-panel">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2>我的测智记录</h2>
          <span v-if="settings.allow_api_access" class="pelican-api-hint">API: GET /api/v1/public/pelican-showcase</span>
        </div>
        <div class="mt-3 space-y-2">
          <div v-for="item in (selfExpanded ? selfTests : selfTests.slice(0, 6))" :key="item.id" class="pelican-self-row">
            <div class="min-w-0 flex-1">
              <strong class="text-xs">{{ item.model }} · {{ item.group_name || `分组 #${item.group_id}` }}</strong>
              <p class="mt-0.5 text-[11px] text-gray-500">{{ item.reasoning_effort || 'default' }} · {{ item.max_tokens || 8192 }} tokens · {{ formatTime(item.created_at) }} · 花费 ${{ Number(item.cost_usd || 0).toFixed(3) }}</p>
              <p v-if="item.error_message" class="mt-0.5 text-[11px] text-red-500">{{ item.error_message }}</p>
            </div>
            <span class="pelican-self-status" :class="item.status">{{ selfStatusText(item.status) }}</span>
            <button type="button" class="pelican-self-delete" title="清除这条测智记录" @click="deleteSelfTest(item)">清除</button>
          </div>
          <button v-if="selfTests.length > 6" type="button" class="mt-2 w-full rounded-xl border border-gray-200 py-2 text-xs font-semibold text-gray-500 hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-800" @click="selfExpanded = !selfExpanded">
            {{ selfExpanded ? '收起记录' : `展开全部 ${selfTests.length} 条记录` }}
          </button>
        </div>
      </section>

      <div v-if="loading && !works.length" class="pelican-grid">
        <div v-for="i in 6" :key="i" class="pelican-card pelican-skeleton"></div>
      </div>

      <div v-else-if="!enabled" class="pelican-empty">
        <Icon name="shield" size="xl" class="h-10 w-10" />
        <h3>展示页暂未开放</h3>
        <p>管理员开启「鹈鹕测智」展示后，这里会出现各分组生成的作品。</p>
      </div>

      <div v-else-if="!filteredWorks.length" class="pelican-empty">
        <Icon name="inbox" size="xl" class="h-10 w-10" />
        <h3>还没有作品</h3>
        <p>等待后台分组测试生成第一件鹈鹕骑行作品。</p>
      </div>

      <template v-else>
      <div class="pelican-grid" @touchstart.passive="onTouchStart" @touchend.passive="onTouchEnd">
        <article v-for="work in pagedWorks" :key="work.id" class="pelican-card" role="button" tabindex="0" @click="openPreview(work)" @keydown.enter="openPreview(work)">
          <button type="button" class="pelican-preview" :data-work-id="work.id" :title="'查看大图'" @click="openPreview(work)">
            <span class="pelican-test-label">鹈鹕测试</span>
            <span class="pelican-score-corner" :class="scoreClass(work.score)" title="基于 SVG/HTML 源码结构与动画特征自动评分，不等同于图像视觉评测或模型智商">得分 {{ work.score || '—' }}/100</span>
            <span class="pelican-preview-hint">点击查看大图</span>
            <iframe
              v-if="!previewWork && visibleWorkIds.has(work.id)"
              :srcdoc="pelicanSrcdoc(work.id, work.content)"
              sandbox="allow-scripts"
              loading="lazy"
              tabindex="-1"
              title="鹈鹕骑行作品"
            ></iframe>
            <div v-else class="pelican-preview-placeholder">
              <Icon name="play" size="lg" class="h-7 w-7" />
              <span>点击查看作品</span>
            </div>
          </button>
          <div class="pelican-card-body">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="pelican-model">{{ work.model || '未设置模型' }}</span>
              <span v-if="work.reasoning_effort" class="pelican-chip">{{ work.reasoning_effort }}</span>
              <span class="pelican-chip">{{ (work.format || 'svg').toUpperCase() }}</span>
            </div>
            <p class="pelican-group">{{ work.group_name || `分组 #${work.group_id}` }}</p>
            <div class="pelican-meta">
              <span>{{ formatDuration(work.duration_ms) }}</span>
              <span>{{ formatTime(work.created_at) }}</span>
            </div>
            <div class="pelican-candy">
              <div class="flex items-center justify-between gap-2">
                <span class="pelican-candy-title"><Icon name="shield" size="xs" class="h-3 w-3" />糖果测试 · 降智检测</span>
                <span class="pelican-candy-status" :class="candyStatusClass(work)">{{ candyLabel(work) }}</span>
              </div>
              <template v-if="work.candy_enabled">
                <div class="pelican-candy-bars">
                  <i :class="work.candy_verdict || 'unknown'"></i>
                </div>
                <p class="mt-1.5 text-[10px] text-gray-500 dark:text-gray-400">{{ candyDetail(work) }}</p>
              </template>
              <p v-else class="mt-1.5 text-[10px] text-gray-400">该组未开启糖果测试</p>
            </div>
          </div>
        </article>
      </div>
      <div v-if="totalWorksPages > 1" class="pelican-pagination">
        <button type="button" class="pelican-btn" :disabled="worksPage <= 1" @click="worksPage--">上一页</button>
        <span>第 {{ worksPage }} / {{ totalWorksPages }} 页 · 共 {{ filteredWorks.length }} 件</span>
        <button type="button" class="pelican-btn" :disabled="worksPage >= totalWorksPages" @click="worksPage++">下一页</button>
      </div>
      </template>

      <Teleport to="body">
        <div v-if="showSelfDialog" class="pelican-modal" @click.self="showSelfDialog = false">
          <div class="pelican-modal-card max-w-lg">
            <header class="flex items-center justify-between border-b border-gray-200/70 px-5 py-4 dark:border-dark-700">
              <div>
                <strong class="text-base">发起鹈鹕自测</strong>
                <p class="mt-0.5 text-xs text-gray-500">使用你的账户余额，成功作品会匿名展示。</p>
              </div>
              <button type="button" class="pelican-btn" @click="showSelfDialog = false">关闭</button>
            </header>
            <div class="space-y-4 p-5">
              <label class="pelican-field">
                <span>选择我的 API 密钥（使用其绑定分组）</span>
                <select v-model.number="selfForm.api_key_id" class="pelican-select w-full">
                  <option :value="0">选择 API 密钥</option>
                  <option v-for="k in apiKeys" :key="k.id" :value="k.id">{{ keyLabel(k) }}</option>
                </select>
              </label>
              <p v-if="!apiKeys.length" class="text-xs text-amber-600">你还没有绑定分组的 API 密钥，请先到「API 密钥」页面创建。</p>
              <label class="pelican-field">
                <span>模型（所选分组可用模型）</span>
                <select v-model="selfForm.model" class="pelican-select w-full" :disabled="!selfForm.api_key_id || !selectedGroupModels.length">
                  <option value="">{{ selfForm.api_key_id ? (selectedGroupModels.length ? '选择模型' : '该分组暂无可用模型') : '请先选择 API 密钥' }}</option>
                  <option v-for="m in selectedGroupModels" :key="m" :value="m">{{ m }}</option>
                </select>
              </label>
              <label class="pelican-field">
                <span>自定义提示词（留空则从随机题库抽取）</span>
                <textarea v-model="selfForm.prompt" rows="4" class="pelican-input !h-auto py-2 text-xs" placeholder="例如：生成一个完整的 HTML/SVG 动画，一只鹈鹕在雪地里骑自行车……"></textarea>
              </label>
              <div class="grid gap-4 sm:grid-cols-2">
                <label class="pelican-field">
                  <span>推理强度</span>
                  <select v-model="selfForm.reasoning_effort" class="pelican-select w-full">
                    <option value="">默认</option>
                    <option value="minimal">minimal</option>
                    <option value="low">low</option>
                    <option value="medium">medium</option>
                    <option value="high">high</option>
                    <option value="xhigh">xhigh</option>
                  </select>
                </label>
                <label class="pelican-field">
                  <span>输出上限（Token）</span>
                  <select v-model.number="selfForm.max_tokens" class="pelican-select w-full">
                    <option :value="8192">8192 tokens</option>
                    <option :value="24576">24576 tokens</option>
                  </select>
                </label>
              </div>
              <p class="rounded-xl bg-gray-50 px-3 py-2 text-xs text-gray-600 dark:bg-dark-800 dark:text-gray-300">
                <template v-if="settings.self_test_fixed_price_enabled">
                  每次自测固定扣除 <strong>${{ Number(settings.self_test_price_usd || 0).toFixed(3) }}</strong>；失败会自动退回余额。
                </template>
                <template v-else>
                  本次按实际 Token 用量扣费，生成失败不扣费。
                </template>
                题目留空时从随机题库抽取。
              </p>
              <button type="button" class="pelican-btn pelican-primary w-full justify-center" :disabled="submittingSelf" @click="submitSelfTest">
                {{ submittingSelf ? '提交中…' : '确认发起' }}
              </button>
            </div>
          </div>
        </div>
        <div v-if="previewWork" class="pelican-modal" @click.self="previewWork = null">
          <div class="pelican-detail-card">
            <header class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200/70 px-5 py-4 dark:border-dark-700">
              <div class="min-w-0">
                <strong class="block text-base">鹈鹕测试详情</strong>
                <span class="mt-1 block truncate text-xs text-gray-500">{{ previewWork.model }} · {{ previewWork.group_name || `分组 #${previewWork.group_id}` }}</span>
              </div>
              <button type="button" class="pelican-btn" @click="previewWork = null">关闭</button>
            </header>
            <div class="pelican-detail-body">
              <div class="pelican-detail-preview" :class="{ 'is-raw-svg': isRawSvg(previewWork) }">
                <iframe :srcdoc="pelicanSrcdoc(previewWork.id, previewWork.content)" sandbox="allow-scripts" loading="lazy" title="鹈鹕骑行作品大图"></iframe>
              </div>
              <aside class="pelican-detail-info">
                <section>
                  <h4>测试信息</h4>
                  <dl class="pelican-detail-grid">
                    <div><dt>分组</dt><dd>{{ previewWork.group_name || `#${previewWork.group_id}` }}</dd></div>
                    <div><dt>模型</dt><dd>{{ previewWork.model || '—' }}</dd></div>
                    <div><dt>推理强度</dt><dd>{{ previewWork.reasoning_effort || '默认' }}</dd></div>
                    <div><dt>输出格式</dt><dd>{{ (previewWork.format || 'svg').toUpperCase() }}</dd></div>
                    <div><dt>鹈鹕得分</dt><dd>{{ previewWork.score || '—' }}/100</dd></div>
                    <div><dt>生成耗时</dt><dd>{{ formatDuration(previewWork.duration_ms) }}</dd></div>
                    <div><dt>生成时间</dt><dd>{{ formatTime(previewWork.created_at) }}</dd></div>
                    <div><dt>来源</dt><dd>{{ previewWork.source === 'self' ? '用户自测' : '站方测试' }}</dd></div>
                  </dl>
                  <p class="mt-2 text-[10px] leading-relaxed text-gray-400">评分基于 SVG/HTML 源码结构与动画特征自动计算，不等同于图像视觉评测或模型智商，仅供参考。</p>
                </section>
                <section class="pelican-detail-candy">
                  <div class="flex items-center justify-between gap-2">
                    <h4>糖果测试</h4>
                    <span class="pelican-candy-status" :class="candyStatusClass(previewWork)">{{ candyLabel(previewWork) }}</span>
                  </div>
                  <template v-if="previewWork.candy_enabled">
                    <div class="mt-2 rounded-lg bg-white/70 px-2.5 py-2 text-[11px] leading-relaxed text-gray-600 dark:bg-white/5 dark:text-gray-300">
                      <span class="font-semibold text-gray-400">题目：</span>{{ previewWork.candy_question || '历史记录未保存题目' }}
                    </div>
                    <p class="mt-2 text-xs text-gray-500">{{ candyDetail(previewWork) }}</p>
                  </template>
                  <p v-else class="mt-2 text-xs text-gray-400">该组未开启糖果测试。</p>
                </section>
                <section>
                  <div class="flex items-center justify-between gap-2">
                    <h4>本次提示词</h4>
                    <button type="button" class="pelican-copy-btn" @click="copyPrompt">{{ promptCopied ? '已复制' : '复制提示词' }}</button>
                  </div>
                  <pre class="pelican-prompt-box">{{ previewWork.prompt || '—' }}</pre>
                </section>
              </aside>
            </div>
          </div>
        </div>
      </Teleport>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import keysAPI from '@/api/keys'
import userChannelsAPI from '@/api/channels'
import { pelicanAPI, type PelicanSelfTest, type PelicanSettings, type PelicanWork } from '@/api/pelican'
import { pelicanSrcdoc } from '@/utils/pelicanSrcdoc'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const appStore = useAppStore()
const loading = ref(false)
const enabled = ref(true)
const works = ref<PelicanWork[]>([])
const selectedGroup = ref('')
const selectedModel = ref('')
const previewWork = ref<PelicanWork | null>(null)
const selfExpanded = ref(false)
const promptCopied = ref(false)
const visibleWorkIds = ref<Set<number>>(new Set())
let cardObserver: IntersectionObserver | null = null
const settings = ref<PelicanSettings>({ enabled: true, showcase_enabled: true, allow_api_access: true, max_items: 40, retention_days: 30, self_test_price_usd: 0.05, self_test_fixed_price_enabled: true })
const selfTests = ref<PelicanSelfTest[]>([])
const apiKeys = ref<Array<{ id: number; name: string; group_id: number; group?: { name?: string } }>>([])
const groupModels = ref<Record<number, string[]>>({})
const showSelfDialog = ref(false)
const submittingSelf = ref(false)
const selfForm = reactive({ api_key_id: 0, model: '', reasoning_effort: '', max_tokens: 8192, prompt: '' })
let pollTimer: number | null = null
watch(() => selfForm.api_key_id, () => syncSelfModel())

const selectedGroupModels = computed(() => {
  const key = apiKeys.value.find((k) => k.id === Number(selfForm.api_key_id))
  return key ? groupModels.value[key.group_id] || [] : []
})
const groupOptions = computed(() => [...new Set(works.value.map((w) => w.group_name).filter(Boolean))].sort())
const modelOptions = computed(() => [...new Set(works.value.map((w) => w.model).filter(Boolean))].sort())
const filteredWorks = computed(() =>
  works.value.filter((w) =>
    (!selectedGroup.value || w.group_name === selectedGroup.value) &&
    (!selectedModel.value || w.model === selectedModel.value),
  ),
)
const worksPage = ref(1)
const worksPageSize = 6
const pagedWorks = computed(() => {
  const start = (worksPage.value - 1) * worksPageSize
  return filteredWorks.value.slice(start, start + worksPageSize)
})
const totalWorksPages = computed(() => Math.max(1, Math.ceil(filteredWorks.value.length / worksPageSize)))

async function load() {
  loading.value = true
  try {
    const res = await pelicanAPI.getShowcase()
    enabled.value = res.enabled
    settings.value = res.settings || settings.value
    works.value = res.works || []
    await nextTick()
    observeCards()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载鹈鹕测智失败'))
  } finally {
    loading.value = false
  }
}

function observeCards() {
  if (!cardObserver) {
    cardObserver = new IntersectionObserver((entries) => {
      const next = new Set(visibleWorkIds.value)
      let changed = false
      for (const entry of entries) {
        const id = Number((entry.target as HTMLElement).dataset.workId)
        if (!id) continue
        if (entry.isIntersecting) {
          if (!next.has(id)) {
            next.add(id)
            changed = true
          }
        } else if (next.has(id)) {
          next.delete(id)
          changed = true
        }
      }
      if (changed) visibleWorkIds.value = next
    }, { rootMargin: '240px 0px' })
  }
  nextTick(() => {
    document.querySelectorAll<HTMLElement>('.pelican-preview[data-work-id]').forEach((el) => cardObserver?.observe(el))
  })
}

async function loadSelfTests() {
  try {
    selfTests.value = await pelicanAPI.listSelfTests()
    const active = selfTests.value.some((t) => t.status === 'pending' || t.status === 'running')
    if (active) startPolling()
    else stopPolling()
  } catch { /* ignore */ }
}
function startPolling() {
  if (pollTimer) return
  pollTimer = window.setInterval(async () => {
    await loadSelfTests()
    const active = selfTests.value.some((t) => t.status === 'pending' || t.status === 'running')
    if (!active) {
      stopPolling()
      await load()
    }
  }, 4000)
}
function stopPolling() {
  if (pollTimer) {
    window.clearInterval(pollTimer)
    pollTimer = null
  }
}
async function openSelfDialog() {
  showSelfDialog.value = true
  try {
    const [res, channels] = await Promise.all([
      keysAPI.list(1, 100),
      userChannelsAPI.getAvailable().catch(() => []),
    ])
    const items = (res.items || []) as any[]
    apiKeys.value = items
      .filter((k) => k.group_id && k.status === 'active')
      .map((k) => ({ id: k.id, name: k.name, group_id: k.group_id, group: k.group }))
    const map: Record<number, Set<string>> = {}
    for (const ch of channels || []) {
      for (const section of ch.platforms || []) {
        for (const g of section.groups || []) {
          if (!map[g.id]) map[g.id] = new Set<string>()
          for (const m of section.supported_models || []) {
            if (m?.name) map[g.id].add(m.name)
          }
        }
      }
    }
    const next: Record<number, string[]> = {}
    for (const [gid, set] of Object.entries(map)) next[Number(gid)] = [...set].sort()
    groupModels.value = next
    selfForm.model = ''
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载 API 密钥失败'))
  }
}
function syncSelfModel() {
  if (!selectedGroupModels.value.includes(selfForm.model)) {
    selfForm.model = selectedGroupModels.value[0] || ''
  }
}
function keyLabel(k: { name: string; group_id: number; group?: { name?: string } }) {
  return `${k.name} · ${k.group?.name || `分组 #${k.group_id}`}`
}
async function submitSelfTest() {
  if (!selfForm.api_key_id || !selfForm.model.trim()) {
    appStore.showError('请选择自己的 API 密钥并填写模型 ID')
    return
  }
  submittingSelf.value = true
  try {
    const created = await pelicanAPI.createSelfTest({
      api_key_id: selfForm.api_key_id,
      model: selfForm.model.trim(),
      reasoning_effort: selfForm.reasoning_effort,
      max_tokens: selfForm.max_tokens,
      prompt: selfForm.prompt.trim(),
    })
    selfTests.value.unshift(created)
    showSelfDialog.value = false
    appStore.showSuccess('已发起自测，稍后自动刷新结果')
    startPolling()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '发起自测失败'))
  } finally {
    submittingSelf.value = false
  }
}
function scoreClass(score?: number): string {
  if (typeof score !== 'number' || score <= 0) return 'unknown'
  if (score >= 85) return 'high'
  if (score >= 70) return 'mid'
  return 'low'
}
function candyStatusClass(work: PelicanWork): string {
  if (!work.candy_enabled) return 'disabled'
  if (work.candy_verdict === 'correct') return 'correct'
  if (work.candy_verdict === 'incorrect') return 'incorrect'
  if (work.candy_verdict === 'error') return 'error'
  return 'unknown'
}
function candyLabel(work: PelicanWork): string {
  if (!work.candy_enabled) return '未开启'
  if (work.candy_verdict === 'correct') return '正常'
  if (work.candy_verdict === 'incorrect') return '答案异常'
  if (work.candy_verdict === 'error') return '检测失败'
  return '未检测'
}
function candyDetail(work: PelicanWork): string {
  if (work.candy_verdict === 'error') return work.candy_error || '糖果测试请求失败'
  const answer = work.candy_answer ? `回答：${work.candy_answer}` : '无回答'
  const time = work.candy_checked_at ? ` · ${formatTime(work.candy_checked_at)}` : ''
  return `${answer}${time}`
}
async function deleteSelfTest(item: PelicanSelfTest) {
  if (!window.confirm('清除这条测智记录？对应的自测作品也会一并移除。')) return
  try {
    await pelicanAPI.deleteSelfTest(item.id)
    selfTests.value = selfTests.value.filter((t) => t.id !== item.id)
    works.value = works.value.filter((w) => !(w.source === 'self' && w.id === item.work_id))
    appStore.showSuccess('记录已清除')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '清除失败'))
  }
}
function selfStatusText(status: string) {
  return { pending: '排队中', running: '生成中', success: '已完成', failed: '失败' }[status] || status
}
function isRawSvg(work: PelicanWork) {
  const c = (work.content || '').trim().toLowerCase()
  return c.startsWith('<svg') || (c.startsWith('<?xml') && c.includes('<svg'))
}
let touchStartX = 0
let touchStartY = 0
function onTouchStart(e: TouchEvent) {
  const t = e.touches[0]
  if (!t) return
  touchStartX = t.clientX
  touchStartY = t.clientY
}
function onTouchEnd(e: TouchEvent) {
  const t = e.changedTouches[0]
  if (!t) return
  const dx = t.clientX - touchStartX
  const dy = t.clientY - touchStartY
  if (Math.abs(dx) < 60 || Math.abs(dx) < Math.abs(dy) * 1.5) return
  if (dx < 0 && worksPage.value < totalWorksPages.value) worksPage.value++
  else if (dx > 0 && worksPage.value > 1) worksPage.value--
}
function openPreview(work: PelicanWork) {
  promptCopied.value = false
  previewWork.value = work
}
async function copyPrompt() {
  const text = previewWork.value?.prompt || ''
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    promptCopied.value = true
    window.setTimeout(() => { promptCopied.value = false }, 1800)
  } catch { /* ignore */ }
}
function onGlobalKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && previewWork.value) previewWork.value = null
}
function formatDuration(ms: number) {
  if (!ms) return '—'
  return ms >= 1000 ? `${(ms / 1000).toFixed(1)}s` : `${ms}ms`
}
function formatTime(value: string) {
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleString(undefined, { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

watch([selectedGroup, selectedModel], () => {
  worksPage.value = 1
})
watch(filteredWorks, () => {
  if (worksPage.value > totalWorksPages.value) worksPage.value = totalWorksPages.value
})
watch([filteredWorks, worksPage], () => {
  visibleWorkIds.value = new Set()
  observeCards()
})
watch(previewWork, (work) => {
  document.body.style.overflow = work ? 'hidden' : ''
})

onMounted(() => {
  void load()
  void loadSelfTests()
  window.addEventListener('keydown', onGlobalKeydown)
})
onBeforeUnmount(() => {
  stopPolling()
  cardObserver?.disconnect()
  cardObserver = null
  document.body.style.overflow = ''
  window.removeEventListener('keydown', onGlobalKeydown)
})
</script>

<style scoped>
.pelican-page { color: #15243a; }
:global(html.dark .pelican-page) { color: #e2e8f0; }
.pelican-hero { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 14px; border-radius: 22px; border: 1px solid #e0eaed; background: rgba(255,255,255,.78); padding: 20px 22px; box-shadow: 0 8px 24px rgba(39,76,90,.07); backdrop-filter: blur(12px); }
:global(html.dark .pelican-hero) { border-color: rgba(148,163,184,.16); background: rgba(15,23,42,.82); }
.pelican-kicker { font-size: 10px; font-weight: 800; letter-spacing: .18em; color: rgb(var(--c-primary-600, 13 148 136)); }
:global(html.dark .pelican-kicker) { color: rgb(var(--c-primary-300, 94 234 212)); }
.pelican-hero h1 { margin: 6px 0 4px; font-size: 26px; font-weight: 800; letter-spacing: -.03em; color: #0f172a; }
:global(html.dark .pelican-hero h1) { color: #f8fafc; }
.pelican-hero p { margin: 0; color: #64748b; font-size: 13px; }
:global(html.dark .pelican-hero p) { color: #94a3b8; }
.pelican-btn, .pelican-select { display: inline-flex; height: 36px; align-items: center; gap: 6px; border-radius: 10px; border: 1px solid #dbe5e8; background: #fff; padding: 0 12px; color: #355267; font-size: 12px; }
:global(html.dark .pelican-btn), :global(html.dark .pelican-select) { border-color: rgba(148,163,184,.18); background: rgba(255,255,255,.04); color: #cbd5e1; }
.pelican-pagination { display: flex; align-items: center; justify-content: center; gap: 12px; padding: 8px 0 2px; font-size: 12px; color: #64748b; }
:global(html.dark .pelican-pagination) { color: #94a3b8; }
.pelican-pagination .pelican-btn:disabled { opacity: .45; cursor: not-allowed; }
.pelican-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 380px), 1fr)); gap: 20px; }
.pelican-card { content-visibility: auto; contain-intrinsic-size: 320px 380px; cursor: pointer; overflow: hidden; border-radius: 20px; border: 1px solid #e0eaed; background: rgba(255,255,255,.86); box-shadow: 0 8px 22px rgba(39,76,90,.07); transition: transform .18s ease, box-shadow .18s ease; }
.pelican-card:hover { transform: translateY(-3px); box-shadow: 0 14px 30px rgba(39,76,90,.13); }
:global(html.dark .pelican-card) { border-color: rgba(148,163,184,.16); background: rgba(15,23,42,.82); }
.pelican-preview { position: relative; display: block; width: 100%; aspect-ratio: 16 / 9; height: auto; overflow: hidden; cursor: zoom-in; border: 0; border-bottom: 1px solid #eef2f4; background: #fbfdfd; padding: 0; }
.pelican-test-label { position: absolute; left: 12px; top: 12px; z-index: 2; border-radius: 999px; background: rgba(15,23,42,.72); padding: 4px 9px; color: #fff; font-size: 10px; font-weight: 700; backdrop-filter: blur(6px); }
.pelican-score-corner { position: absolute; right: 12px; top: 12px; z-index: 2; border-radius: 999px; padding: 4px 9px; font-size: 10px; font-weight: 800; backdrop-filter: blur(6px); }
.pelican-score-corner.high { background: rgba(21,133,87,.92); color: #fff; }
.pelican-score-corner.mid { background: rgba(217,119,6,.92); color: #fff; }
.pelican-score-corner.low { background: rgba(220,38,38,.92); color: #fff; }
.pelican-score-corner.unknown { background: rgba(100,116,139,.85); color: #fff; }
.pelican-preview-hint { position: absolute; right: 12px; bottom: 12px; z-index: 2; border-radius: 999px; background: rgba(15,23,42,.62); padding: 3px 8px; color: #fff; font-size: 9px; opacity: 0; transition: opacity .2s; }
.pelican-preview:hover .pelican-preview-hint { opacity: 1; }
:global(html.dark .pelican-preview) { border-color: rgba(148,163,184,.12); background: #fff; }
.pelican-preview iframe { position: absolute; left: 0; top: 0; width: 300%; height: 300%; border: 0; pointer-events: none; transform: scale(0.333333); transform-origin: top left; }
.pelican-preview-placeholder { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; width: 100%; height: 100%; color: #94a3b8; font-size: 11px; background: radial-gradient(circle at 50% 40%, rgba(255,255,255,.9), rgba(240,246,248,.7)); }
:global(html.dark .pelican-preview-placeholder) { color: #64748b; background: radial-gradient(circle at 50% 40%, rgba(30,41,59,.9), rgba(15,23,42,.8)); }
.pelican-card-body { padding: 14px 16px 16px; }
.pelican-model { border-radius: 7px; background: color-mix(in srgb, rgb(var(--c-primary-500, 20 184 166)) 11%, transparent); padding: 4px 8px; color: rgb(var(--c-primary-700, 15 118 110)); font-size: 12px; font-weight: 700; }
:global(html.dark .pelican-model) { color: rgb(var(--c-primary-300, 94 234 212)); }
.pelican-chip { border-radius: 6px; background: #eef2f4; padding: 3px 6px; color: #64748b; font-size: 10px; font-weight: 600; }
.pelican-score-badge { border-radius: 6px; padding: 3px 7px; font-size: 10px; font-weight: 700; }
.pelican-score-badge.high { background: #dff7ea; color: #158557; }
.pelican-score-badge.mid { background: #fff0bd; color: #b35b12; }
.pelican-score-badge.low { background: #fee2e2; color: #b91c1c; }
.pelican-score-badge.unknown { background: #eef2f4; color: #64748b; }
:global(html.dark .pelican-chip) { background: rgba(148,163,184,.14); color: #cbd5e1; }
.pelican-group { margin: 9px 0 0; font-size: 13px; font-weight: 600; color: #0f172a; }
:global(html.dark .pelican-group) { color: #f8fafc; }
.pelican-meta { display: flex; justify-content: space-between; gap: 8px; margin-top: 8px; color: #94a3b8; font-size: 11px; }
.pelican-empty { display: flex; min-height: 320px; flex-direction: column; align-items: center; justify-content: center; border-radius: 22px; border: 1px dashed #d8e3e6; color: #94a3b8; text-align: center; }
.pelican-empty h3 { margin: 14px 0 6px; color: #0f172a; font-size: 16px; }
:global(html.dark .pelican-empty h3) { color: #f8fafc; }
.pelican-empty p { margin: 0; font-size: 12px; }
.pelican-skeleton { min-height: 300px; background: linear-gradient(90deg, #eef2f4 25%, #f8fafc 37%, #eef2f4 63%); background-size: 400% 100%; animation: pelican-shimmer 1.4s ease infinite; }
@keyframes pelican-shimmer { 0% { background-position: 100% 0; } 100% { background-position: 0 0; } }
.pelican-modal { position: fixed; inset: 0; z-index: 100; display: flex; align-items: center; justify-content: center; background: rgba(2,6,23,.65); padding: 18px; backdrop-filter: blur(4px); }
.pelican-modal-card { width: min(1100px, 100%); overflow: hidden; border-radius: 20px; background: #fff; box-shadow: 0 30px 80px rgba(0,0,0,.35); }
.pelican-detail-card { width: min(1220px, 100%); max-height: 92vh; overflow: hidden; display: flex; flex-direction: column; border-radius: 22px; background: #fff; box-shadow: 0 30px 80px rgba(0,0,0,.4); }
:global(html.dark .pelican-detail-card) { background: #0b1220; color: #e2e8f0; }
.pelican-detail-body { display: grid; grid-template-columns: minmax(0, 1.35fr) minmax(300px, .65fr); min-height: 0; overflow: hidden; }
.pelican-detail-preview { min-height: 0; background: #fff; padding: 12px; }
.pelican-detail-preview iframe { display: block; width: 100%; height: min(76vh, 780px); border: 0; border-radius: 12px; }
.pelican-detail-preview.is-raw-svg iframe { height: auto; aspect-ratio: 16 / 9; }
.pelican-detail-info { min-height: 0; overflow-y: auto; border-left: 1px solid #eef2f4; padding: 18px; }
:global(html.dark .pelican-detail-info) { border-color: rgba(148,163,184,.15); }
.pelican-detail-info h4 { margin: 0 0 8px; color: #0f172a; font-size: 12px; font-weight: 700; }
:global(html.dark .pelican-detail-info h4) { color: #f8fafc; }
.pelican-detail-info section + section { margin-top: 16px; border-top: 1px solid #eef2f4; padding-top: 14px; }
:global(html.dark .pelican-detail-info section + section) { border-color: rgba(148,163,184,.14); }
.pelican-detail-grid { display: grid; gap: 7px; margin: 0; }
.pelican-detail-grid > div { display: flex; justify-content: space-between; gap: 12px; font-size: 12px; }
.pelican-detail-grid dt { color: #94a3b8; flex: none; }
.pelican-detail-grid dd { margin: 0; color: #0f172a; font-weight: 600; text-align: right; word-break: break-word; }
:global(html.dark .pelican-detail-grid dd) { color: #f8fafc; }
.pelican-detail-candy { border-radius: 14px; background: #f8fbfc; padding: 12px !important; border: 1px solid #e3ecef !important; }
:global(html.dark .pelican-detail-candy) { background: rgba(30,41,59,.5); border-color: rgba(148,163,184,.15) !important; }
.pelican-copy-btn { border-radius: 999px; border: 1px solid #e2e8f0; background: #fff; padding: 3px 8px; color: #64748b; font-size: 10px; font-weight: 600; cursor: pointer; }
.pelican-copy-btn:hover { background: #f1f5f9; }
:global(html.dark .pelican-copy-btn) { border-color: rgba(148,163,184,.25); background: rgba(15,23,42,.6); color: #cbd5e1; }
.pelican-prompt-box { max-height: 180px; overflow-y: auto; margin: 0; border-radius: 10px; background: #f8fafc; padding: 10px; color: #475569; font-size: 11px; line-height: 1.6; white-space: pre-wrap; word-break: break-word; }
:global(html.dark .pelican-prompt-box) { background: rgba(255,255,255,.04); color: #cbd5e1; }
@media (max-width: 900px) {
  .pelican-detail-card { max-height: 94vh; overflow-y: auto; }
  .pelican-detail-body { display: block; overflow: visible; }
  .pelican-detail-preview iframe { height: min(58vh, 520px); }
  .pelican-detail-preview.is-raw-svg iframe { height: auto; aspect-ratio: 16 / 9; }
  .pelican-detail-info { border-left: 0; border-top: 1px solid #eef2f4; overflow: visible; }
}
:global(html.dark .pelican-modal-card) { background: #0b1220; color: #e2e8f0; }

.pelican-primary { border-color: transparent; background: linear-gradient(135deg, rgb(var(--c-primary-400, 45 212 191)), rgb(var(--c-primary-600, 13 148 136))); color: #fff; font-weight: 700; }
.pelican-input { width: 100%; height: 38px; border-radius: 10px; border: 1px solid #dbe5e8; background: #fff; padding: 0 10px; font-size: 13px; color: #0f172a; }
:global(html.dark .pelican-input) { border-color: rgba(148,163,184,.18); background: rgba(255,255,255,.04); color: #f8fafc; }
.pelican-field { display: flex; flex-direction: column; gap: 6px; font-size: 12px; color: #475569; }
:global(html.dark .pelican-field) { color: #cbd5e1; }
.pelican-candy { margin-top: 12px; border-radius: 14px; border: 1px solid #e3ecef; background: linear-gradient(155deg, #f8fbfc, #f2f8f8); padding: 10px 11px; }
:global(html.dark .pelican-candy) { border-color: rgba(148,163,184,.16); background: linear-gradient(155deg, rgba(30,41,59,.7), rgba(15,23,42,.55)); }
.pelican-candy-title { display: inline-flex; align-items: center; gap: 4px; color: #64748b; font-size: 10px; font-weight: 700; }
.pelican-candy-legend { display: flex; gap: 8px; margin-top: 7px; color: #94a3b8; font-size: 9px; }
.pelican-candy-legend span { display: inline-flex; align-items: center; gap: 3px; }
.pelican-candy-legend i { width: 5px; height: 5px; border-radius: 999px; background: #cbd5e1; }
.pelican-candy-legend i.correct { background: #20bc7b; }
.pelican-candy-legend i.incorrect { background: #f5a323; }
.pelican-candy-legend i.error { background: #eb4c54; }
.pelican-candy-status { border-radius: 999px; padding: 2px 7px; font-size: 10px; font-weight: 700; }
.pelican-candy-status.correct { background: #dff7ea; color: #158557; }
.pelican-candy-status.incorrect { background: #fff0bd; color: #b35b12; }
.pelican-candy-status.error { background: #fee2e2; color: #b91c1c; }
.pelican-candy-status.unknown, .pelican-candy-status.disabled { background: #eef2f4; color: #64748b; }
.pelican-candy-bars { display: flex; gap: 2px; margin-top: 7px; height: 14px; }
.pelican-candy-bars i { flex: 1; min-width: 3px; border-radius: 2px; background: #cbd5e1; }
.pelican-candy-bars i.correct { background: #20bc7b; }
.pelican-candy-bars i.incorrect { background: #f5a323; }
.pelican-candy-bars i.error { background: #eb4c54; }
.pelican-self-panel { border-radius: 20px; border: 1px solid #e0eaed; background: rgba(255,255,255,.82); padding: 16px 18px; box-shadow: 0 8px 22px rgba(39,76,90,.05); }
:global(html.dark .pelican-self-panel) { border-color: rgba(148,163,184,.16); background: rgba(15,23,42,.82); }
.pelican-self-panel h2 { margin: 0; font-size: 14px; font-weight: 700; }
.pelican-api-hint { border-radius: 999px; background: #eef2f4; padding: 4px 9px; color: #64748b; font-family: ui-monospace, monospace; font-size: 10px; }
.pelican-self-row { display: flex; align-items: center; gap: 10px; border-radius: 12px; background: #f8fafc; padding: 9px 11px; }
:global(html.dark .pelican-self-row) { background: rgba(255,255,255,.04); }
.pelican-self-status { flex: none; border-radius: 999px; padding: 4px 9px; font-size: 10px; font-weight: 700; }
.pelican-self-status.pending, .pelican-self-status.running { background: #e0f2fe; color: #0369a1; }
.pelican-self-status.success { background: #dff7ea; color: #158557; }
.pelican-self-status.failed { background: #fee2e2; color: #b91c1c; }
.pelican-self-delete { flex: none; border: 1px solid #fecaca; border-radius: 999px; background: #fff5f5; padding: 4px 8px; color: #dc2626; font-size: 10px; font-weight: 600; }
.pelican-self-delete:hover { background: #fee2e2; }
:global(html.dark .pelican-self-delete) { border-color: rgba(248,113,113,.35); background: rgba(239,68,68,.12); color: #fca5a5; }
</style>
