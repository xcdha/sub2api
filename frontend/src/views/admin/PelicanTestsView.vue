<template>
  <AppLayout>
    <div class="pelican-admin space-y-6 pb-10">
      <header class="pelican-head">
        <div>
          <span class="pelican-kicker">PELICAN INTELLIGENCE</span>
          <h1>鹈鹕测智配置</h1>
          <p>按分组定时出题，由账号池生成鹈鹕骑行作品，并在用户端「鹈鹕测智」展示。</p>
        </div>
        <button v-if="adminTab === 'config'" type="button" class="btn btn-primary" @click="openCreate">
          <Icon name="plus" size="sm" />
          新建分组测试
        </button>
      </header>

      <div class="tabs inline-flex w-full max-w-2xl" role="tablist">
        <button type="button" role="tab" class="tab flex-1" :class="adminTab === 'config' ? 'tab-active' : ''" :aria-selected="adminTab === 'config'" @click="adminTab = 'config'">分组配置</button>
        <button type="button" role="tab" class="tab flex-1" :class="adminTab === 'pelican' ? 'tab-active' : ''" :aria-selected="adminTab === 'pelican'" @click="adminTab = 'pelican'">鹈鹕题库 {{ questions.length }}</button>
        <button type="button" role="tab" class="tab flex-1" :class="adminTab === 'candy' ? 'tab-active' : ''" :aria-selected="adminTab === 'candy'" @click="adminTab = 'candy'">糖果题库 {{ candyQuestions.length }}</button>
        <button type="button" role="tab" class="tab flex-1" :class="adminTab === 'records' ? 'tab-active' : ''" :aria-selected="adminTab === 'records'" @click="adminTab = 'records'">测试记录</button>
      </div>

      <template v-if="adminTab === 'config'">
      <section class="pelican-panel">
        <div class="pelican-panel-head">
          <div>
            <h2>展示设置</h2>
            <p>总开关关闭后停止定时生成、用户自测、展示与 API；关闭「用户侧边栏与展示页」后用户侧边栏入口隐藏，作品不再对外展示。</p>
          </div>
          <button type="button" class="btn btn-primary btn-sm" :disabled="savingSettings" @click="saveSettings">
            {{ savingSettings ? '保存中…' : '保存设置' }}
          </button>
        </div>
        <div class="grid gap-4 p-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
          <div class="pelican-switch-row">
            <span>鹈鹕测智总开关</span>
            <Toggle v-model="settings.enabled" />
          </div>
          <div class="pelican-switch-row">
            <span>开放用户侧边栏与展示页</span>
            <Toggle v-model="settings.showcase_enabled" />
          </div>
          <div class="pelican-switch-row">
            <span>允许 API Key 读取作品</span>
            <Toggle v-model="settings.allow_api_access" />
          </div>
          <div class="pelican-switch-row">
            <span>固定金额扣费<span class="block text-[10px] font-normal text-gray-400">关闭=按实际 Token 扣费</span></span>
            <Toggle v-model="settings.self_test_fixed_price_enabled" />
          </div>
          <label v-if="settings.self_test_fixed_price_enabled" class="pelican-field">
            <span>固定单价（USD/次）</span>
            <input v-model.number="settings.self_test_price_usd" type="number" min="0" step="0.001" class="input" />
          </label>
          <label class="pelican-field">
            <span>每组最多保留（张）</span>
            <input v-model.number="settings.max_items" type="number" min="1" max="200" class="input" />
          </label>
          <label class="pelican-field">
            <span>作品保留天数</span>
            <input v-model.number="settings.retention_days" type="number" min="1" max="180" class="input" />
          </label>
        </div>
        <div class="border-t border-gray-100 px-5 py-3 text-xs text-gray-500 dark:border-dark-700">
          API Key 只读接口：<code>GET /api/v1/public/pelican-showcase</code> 与 <code>GET /api/v1/public/pelican-showcase/:id</code>（不调用模型、不扣费）
        </div>
      </section>



      <section class="pelican-panel">
        <div class="pelican-panel-head">
          <div>
            <h2>分组测试</h2>
            <p>模型留空时使用账号默认模型；支持按间隔自动运行，也可立即运行。</p>
          </div>
        </div>
        <div v-if="!plans.length" class="p-8 text-center text-sm text-gray-500">还没有分组测试，点击右上角新建。</div>
        <div v-else class="divide-y divide-gray-100 dark:divide-dark-700">
          <div v-for="plan in plans" :key="plan.id" class="flex flex-wrap items-center justify-between gap-3 px-5 py-4">
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <strong class="text-sm text-gray-900 dark:text-white">{{ plan.group_name || `分组 #${plan.group_id}` }}</strong>
                <span class="pelican-badge" :class="plan.enabled ? 'ok' : 'off'">{{ plan.enabled ? '启用中' : '已暂停' }}</span>
                <span class="pelican-badge">{{ plan.model || '默认模型' }}</span>
                <span class="pelican-badge">{{ plan.interval_minutes }} 分钟</span>
                <span class="pelican-badge">每次 {{ plan.samples }} 份</span>
                <span class="pelican-badge">{{ plan.max_tokens || 8192 }} tokens</span>
                <span class="pelican-badge">{{ plan.use_random_question ? '随机题库' : '固定提示词' }}</span>
                <span class="pelican-badge" :class="plan.candy_enabled ? 'ok' : ''">{{ plan.candy_enabled ? '糖果测试开' : '糖果测试关' }}</span>
              </div>
              <p v-if="plan.use_random_question" class="mt-1.5 text-xs text-gray-500 dark:text-gray-400">每轮从鹈鹕题库随机抽题</p>
              <p v-else class="mt-1.5 line-clamp-2 text-xs text-gray-500 dark:text-gray-400">{{ plan.prompt || '固定提示词为空，将使用默认鹈鹕骑行提示词' }}</p>
              <p class="mt-1 text-[11px] text-gray-400">最近运行：{{ formatTime(plan.last_run_at) }} · 下次：{{ formatTime(plan.next_run_at) }}</p>
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <button type="button" class="btn btn-primary btn-sm" :disabled="runningIds.has(plan.id)" @click="runPlan(plan)">
                {{ runningIds.has(plan.id) ? '生成中…' : '立即运行' }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" @click="openEdit(plan)">编辑</button>
              <button type="button" class="btn btn-ghost btn-sm !text-red-600" @click="removePlan(plan)">删除</button>
            </div>
          </div>
        </div>
      </section>
      </template>

      <section v-if="adminTab === 'pelican'" class="pelican-panel">
        <div class="pelican-panel-head">
          <div>
            <h2>鹈鹕题库</h2>
            <p>分组测试启用「随机题库」时，每轮随机抽取一题；作品会保存当时题面快照。留空题库时使用默认鹈鹕骑行题。</p>
          </div>
          <span class="pelican-badge">{{ filteredQuestions.length }} / {{ questions.length }} 道题</span>
        </div>
        <div class="space-y-3 p-5">
          <div class="flex flex-wrap items-center gap-2">
            <input v-model="questionSearch" class="input max-w-md text-xs" placeholder="搜索题库题目 / 复核标准..." />
            <span v-if="questionSearch" class="text-[11px] text-gray-400">匹配 {{ filteredQuestions.length }} 题</span>
          </div>
          <div class="grid gap-3 lg:grid-cols-[1fr_1fr_auto]">
            <textarea v-model="newQuestion.prompt" rows="2" class="input text-xs" placeholder="新题目提示词，例如：使用内联 SVG 绘制鹈鹕在雨天骑自行车"></textarea>
            <textarea v-model="newQuestion.criteria" rows="2" class="input text-xs" placeholder="人工复核标准（选填，每行一条）"></textarea>
            <button type="button" class="btn btn-primary btn-sm self-start" :disabled="addingQuestion" @click="addQuestion">
              {{ addingQuestion ? '添加中…' : '添加题目' }}
            </button>
          </div>
          <div v-if="filteredQuestions.length" class="divide-y divide-gray-100 rounded-xl border border-gray-100 dark:divide-dark-700 dark:border-dark-700">
            <div v-for="q in pagedQuestions" :key="q.id" class="flex items-start justify-between gap-3 px-3 py-2.5">
              <div class="min-w-0 flex-1">
                <p class="whitespace-pre-wrap text-xs text-gray-800 dark:text-gray-100" :class="expandedQuestionIds.has(q.id) ? '' : 'line-clamp-3'">{{ q.prompt }}</p>
                <button v-if="q.prompt.length > 180 || q.criteria" type="button" class="mt-1 text-[11px] font-medium text-primary-600 hover:underline" @click="toggleQuestion(q.id)">
                  {{ expandedQuestionIds.has(q.id) ? '收起' : '展开全文与复核标准' }}
                </button>
                <p v-if="expandedQuestionIds.has(q.id) && q.criteria" class="mt-1 whitespace-pre-wrap text-[11px] text-gray-400">{{ q.criteria }}</p>
              </div>
              <button type="button" class="shrink-0 text-[11px] text-red-500 hover:underline" @click="removeQuestion(q)">删除</button>
            </div>
          </div>
          <div v-if="filteredQuestions.length" class="flex items-center justify-between gap-3 pt-2 text-xs text-gray-500">
            <span>第 {{ questionPage }} / {{ totalQuestionPages }} 页 · 每页 {{ questionPageSize }} 题</span>
            <div class="flex items-center gap-2">
              <button type="button" class="btn btn-secondary btn-sm" :disabled="questionPage <= 1" @click="questionPage--">上一页</button>
              <button type="button" class="btn btn-secondary btn-sm" :disabled="questionPage >= totalQuestionPages" @click="questionPage++">下一页</button>
            </div>
          </div>
          <p v-else-if="questions.length" class="text-center text-xs text-gray-500">没有匹配的题目。</p>
          <p v-else class="text-center text-xs text-gray-500">题库为空，当前使用默认鹈鹕骑行题。</p>
        </div>
      </section>

      <section v-if="adminTab === 'candy'" class="pelican-panel">
        <div class="pelican-panel-head">
          <div>
            <h2>糖果题库（降智检测）</h2>
            <p>糖果测试不再单独配置分组：在「分组测试」里开启「开启糖果测试」后，每个作品生成后会使用该测试的分组和模型执行糖果测试；未开启则卡片显示「未开启」。</p>
          </div>
          <span class="pelican-badge">{{ candyQuestions.length }} 道题</span>
        </div>
        <div class="space-y-4 p-5">
          <div class="grid gap-3 lg:grid-cols-[1fr_160px_auto]">
            <input v-model="newCandyQuestion.question" class="input text-xs" placeholder="例如：只回答数字：21 加 0 等于多少？" />
            <input v-model="newCandyQuestion.expected_answer" class="input text-xs" placeholder="期望答案，如 21" />
            <button type="button" class="btn btn-primary btn-sm" :disabled="addingCandyQuestion" @click="addCandyQuestion">
              {{ addingCandyQuestion ? '添加中…' : '添加糖果题' }}
            </button>
          </div>
          <div v-if="candyQuestions.length" class="divide-y divide-gray-100 rounded-xl border border-gray-100 dark:divide-dark-700 dark:border-dark-700">
            <div v-for="q in candyQuestions" :key="q.id" class="flex items-center justify-between gap-3 px-3 py-2">
              <span class="min-w-0 flex-1 text-xs text-gray-700 dark:text-gray-200">{{ q.question }}</span>
              <span class="pelican-badge">答案 {{ q.expected_answer }}</span>
              <button type="button" class="text-[11px] text-red-500 hover:underline" @click="removeCandyQuestion(q)">删除</button>
            </div>
          </div>
          <p v-else class="text-xs text-gray-500">题库为空时使用默认糖果题：只回答数字：21 加 0 等于多少？</p>
          <p class="rounded-xl bg-gray-50 px-3 py-2 text-xs text-gray-500 dark:bg-dark-800 dark:text-gray-400">糖果测试的分组、模型、推理强度和运行时间完全跟随鹈鹕分组测试，无需单独添加分组配置。</p>
        </div>
      </section>

      <section v-if="adminTab === 'records'" class="pelican-panel">
        <div class="pelican-panel-head">
          <div>
            <h2>测试记录</h2>
            <p>站方测试与用户自测作品分页展示，共 {{ works.length }} 件。</p>
          </div>
          <div class="flex items-center gap-2">
            <button type="button" class="btn btn-secondary btn-sm" :disabled="clearingSelfTests" @click="clearSelfTests">
              {{ clearingSelfTests ? '清空中…' : '清空自测记录' }}
            </button>
            <button type="button" class="btn btn-secondary btn-sm" @click="loadWorks">刷新作品</button>
          </div>
        </div>
        <div v-if="!works.length" class="p-8 text-center text-sm text-gray-500">还没有成功生成的作品。</div>
        <template v-else>
          <div class="grid grid-cols-1 gap-4 p-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            <article v-for="work in pagedWorks" :key="work.id" class="works-card">
              <div class="works-preview">
                <iframe v-if="work.status === 'success'" :srcdoc="pelicanSrcdoc(work.id, work.content)" sandbox="allow-scripts" loading="lazy" title="作品预览"></iframe>
                <div v-else class="works-failed">
                  <strong>生成失败</strong>
                  <span>{{ work.error_message || '未知错误' }}</span>
                  <span>{{ formatDuration(work.duration_ms) }}</span>
                </div>
              </div>
              <div class="p-3">
                <div class="flex items-center justify-between gap-2">
                  <strong class="truncate text-xs">{{ work.model }}</strong>
                  <button type="button" class="text-[11px] text-red-500 hover:underline" @click="removeWork(work)">删除</button>
                </div>
                <p class="mt-1 truncate text-[11px] text-gray-500">
                  <span class="pelican-badge mr-1" :class="work.status === 'success' ? 'ok' : 'off'">{{ work.status === 'success' ? '成功' : '失败' }}</span>
                  {{ work.source === 'self' ? '用户自测' : '站方测试' }} · {{ work.group_name }} · {{ work.reasoning_effort || 'default' }} · {{ formatDuration(work.duration_ms) }}
                </p>
                <p class="mt-0.5 truncate text-[10px] text-gray-500">得分 {{ work.score || '—' }}/100 · 糖果 {{ work.candy_enabled ? (work.candy_verdict === 'correct' ? '正常' : work.candy_verdict === 'incorrect' ? '答案异常' : '检测失败') : '未开启' }}</p>
                <p class="mt-0.5 truncate text-[10px] text-gray-400" :title="`${work.account_name || '未记录'} ${work.upstream_url || ''}`">渠道：{{ work.account_name || '历史记录未记录' }}<template v-if="work.upstream_url"> · {{ work.upstream_url }}</template></p>
                <div class="mt-1 flex items-center gap-2 text-[10px] text-gray-400">
                  <span>{{ formatTime(work.created_at) }}</span>
                  <span class="pelican-badge" :class="work.candy_enabled ? (work.candy_verdict === 'correct' ? 'ok' : work.candy_verdict === 'incorrect' ? 'off' : '') : ''">{{ work.candy_enabled ? (work.candy_verdict === 'correct' ? '糖果正常' : work.candy_verdict === 'incorrect' ? '糖果异常' : '糖果失败') : '糖果未开启' }}</span>
                </div>
              </div>
            </article>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 px-5 py-4 text-xs text-gray-500 dark:border-dark-700">
            <span>第 {{ worksPage }} / {{ totalWorksPages }} 页 · 每页 {{ worksPageSize }} 条</span>
            <div class="flex items-center gap-2">
              <button type="button" class="btn btn-secondary btn-sm" :disabled="worksPage <= 1" @click="worksPage--">上一页</button>
              <button type="button" class="btn btn-secondary btn-sm" :disabled="worksPage >= totalWorksPages" @click="worksPage++">下一页</button>
            </div>
          </div>
        </template>
      </section>

      <Teleport to="body">
        <div v-if="showEditor" class="pelican-modal" @click.self="showEditor = false">
          <div class="pelican-modal-card">
            <header class="flex items-center justify-between border-b border-gray-100 px-5 py-4 dark:border-dark-700">
              <h3 class="text-base font-bold">{{ editingId ? '编辑分组测试' : '新建分组测试' }}</h3>
              <button type="button" class="btn btn-ghost btn-sm" @click="showEditor = false">关闭</button>
            </header>
            <div class="max-h-[75vh] space-y-4 overflow-y-auto p-5">
              <label class="pelican-field">
                <span>分组</span>
                <select v-model="form.group_id" class="input" @change="syncGroupName">
                  <option :value="0">选择分组</option>
                  <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}（{{ g.platform }}）</option>
                </select>
              </label>
              <div class="grid gap-4 sm:grid-cols-2">
                <label class="pelican-field">
                  <span>模型 ID（留空使用账号默认）</span>
                  <input v-model="form.model" class="input" placeholder="例如 gpt-6-astra / claude-opus-5-5" />
                </label>
                <label class="pelican-field">
                  <span>推理强度</span>
                  <select v-model="form.reasoning_effort" class="input">
                    <option value="">默认</option>
                    <option value="minimal">minimal</option>
                    <option value="low">low</option>
                    <option value="medium">medium</option>
                    <option value="high">high</option>
                    <option value="xhigh">xhigh</option>
                  </select>
                </label>
              </div>
              <div class="grid gap-4 sm:grid-cols-4">
                <label class="pelican-field">
                  <span>间隔（分钟）</span>
                  <input v-model.number="form.interval_minutes" type="number" min="1" max="10080" class="input" />
                </label>
                <label class="pelican-field">
                  <span>每次生成份数</span>
                  <input v-model.number="form.samples" type="number" min="1" max="4" class="input" />
                </label>
                <label class="pelican-field">
                  <span>输出上限（Token）</span>
                  <select v-model.number="form.max_tokens" class="input">
                    <option :value="8192">8192 tokens</option>
                    <option :value="24576">24576 tokens</option>
                  </select>
                </label>
                <div class="pelican-switch-row mt-6 bg-transparent !border-0 !px-0">
                  <span>启用自动运行</span>
                  <Toggle v-model="form.enabled" />
                </div>
              </div>
              <div class="pelican-switch-row">
                <span>每轮从随机题库抽题<span class="block text-[10px] font-normal text-gray-400">关闭时使用下方固定提示词</span></span>
                <Toggle v-model="form.use_random_question" />
              </div>
              <div class="pelican-switch-row">
                <span>开启糖果测试<span class="block text-[10px] font-normal text-gray-400">每个作品生成后，用同一账号模型做一次糖果测试并绑定到该作品</span></span>
                <Toggle v-model="form.candy_enabled" />
              </div>
              <label v-if="!form.use_random_question" class="pelican-field">
                <span>固定提示词（留空则使用默认鹈鹕骑行提示词）</span>
                <textarea v-model="form.prompt" rows="5" class="input font-mono text-xs" placeholder="留空使用默认鹈鹕骑行提示词"></textarea>
              </label>
              <p v-else class="rounded-xl bg-gray-50 px-3 py-2 text-xs text-gray-500 dark:bg-dark-800 dark:text-gray-400">
                当前启用随机题库：每轮从题库随机抽题，无需填写固定提示词。
              </p>
            </div>
            <footer class="flex justify-end gap-2 border-t border-gray-100 px-5 py-4 dark:border-dark-700">
              <button type="button" class="btn btn-secondary btn-sm" @click="showEditor = false">取消</button>
              <button type="button" class="btn btn-primary btn-sm" :disabled="savingPlan" @click="savePlan">
                {{ savingPlan ? '保存中…' : '保存' }}
              </button>
            </footer>
          </div>
        </div>
      </Teleport>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import Toggle from '@/components/common/Toggle.vue'
import adminAPI from '@/api/admin'
import { pelicanAdminAPI, type PelicanCandyQuestion, type PelicanPlan, type PelicanQuestion, type PelicanSettings, type PelicanWork } from '@/api/pelican'
import { pelicanSrcdoc } from '@/utils/pelicanSrcdoc'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const appStore = useAppStore()
const settings = reactive<PelicanSettings>({ enabled: true, showcase_enabled: true, allow_api_access: true, max_items: 40, retention_days: 30, self_test_price_usd: 0.05, self_test_fixed_price_enabled: true })
const questions = ref<PelicanQuestion[]>([])
const newQuestion = reactive({ prompt: '', criteria: '' })
const addingQuestion = ref(false)
const candyQuestions = ref<PelicanCandyQuestion[]>([])
const newCandyQuestion = reactive({ question: '', expected_answer: '21' })
const addingCandyQuestion = ref(false)
const clearingSelfTests = ref(false)
const adminTab = ref<'config' | 'pelican' | 'candy' | 'records'>('config')
const questionPage = ref(1)
const questionPageSize = 10
const questionSearch = ref('')
const expandedQuestionIds = ref<Set<number>>(new Set())
const filteredQuestions = computed(() => {
  const kw = questionSearch.value.trim().toLowerCase()
  if (!kw) return questions.value
  return questions.value.filter((q) => `${q.prompt} ${q.criteria || ''}`.toLowerCase().includes(kw))
})
const pagedQuestions = computed(() => {
  const start = (questionPage.value - 1) * questionPageSize
  return filteredQuestions.value.slice(start, start + questionPageSize)
})
const totalQuestionPages = computed(() => Math.max(1, Math.ceil(filteredQuestions.value.length / questionPageSize)))
const worksPage = ref(1)
const worksPageSize = 12
const plans = ref<PelicanPlan[]>([])
const pagedWorks = computed(() => {
  const start = (worksPage.value - 1) * worksPageSize
  return works.value.slice(start, start + worksPageSize)
})
const totalWorksPages = computed(() => Math.max(1, Math.ceil(works.value.length / worksPageSize)))
const works = ref<PelicanWork[]>([])
const groups = ref<Array<{ id: number; name: string; platform: string }>>([])
const savingSettings = ref(false)
const runningIds = ref<Set<number>>(new Set())
const showEditor = ref(false)
const editingId = ref<number | null>(null)
const savingPlan = ref(false)
const form = reactive({
  group_id: 0,
  group_name: '',
  model: '',
  reasoning_effort: '',
  prompt: '',
  enabled: true,
  interval_minutes: 360,
  samples: 1,
  max_tokens: 8192,
  use_random_question: true,
  candy_enabled: false,
})

async function loadAll() {
  try {
    const [cfg, planList, workList, groupList, questionList, candyQuestionsList] = await Promise.all([
      pelicanAdminAPI.getSettings(),
      pelicanAdminAPI.listPlans(),
      pelicanAdminAPI.listWorks(500),
      adminAPI.groups.getAll().catch(() => []),
      pelicanAdminAPI.listQuestions().catch(() => []),
      pelicanAdminAPI.listCandyQuestions().catch(() => []),
    ])
    Object.assign(settings, cfg)
    plans.value = planList
    works.value = workList
    questions.value = questionList
    candyQuestions.value = candyQuestionsList
    groups.value = (groupList || []).map((g: any) => ({ id: g.id, name: g.name, platform: g.platform }))
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载鹈鹕测智配置失败'))
  }
}
async function loadWorks() {
  try {
    works.value = await pelicanAdminAPI.listWorks(500)
    worksPage.value = 1
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载作品失败'))
  }
}
async function saveSettings() {
  savingSettings.value = true
  try {
    const saved = await pelicanAdminAPI.updateSettings({ ...settings })
    Object.assign(settings, saved)
    appStore.showSuccess('展示设置已保存')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存设置失败'))
  } finally {
    savingSettings.value = false
  }
}
function openCreate() {
  editingId.value = null
  Object.assign(form, { group_id: 0, group_name: '', model: '', reasoning_effort: '', prompt: '', enabled: true, interval_minutes: 360, samples: 1, max_tokens: 8192, use_random_question: true, candy_enabled: false })
  showEditor.value = true
}
function openEdit(plan: PelicanPlan) {
  editingId.value = plan.id
  Object.assign(form, {
    group_id: plan.group_id,
    group_name: plan.group_name,
    model: plan.model,
    reasoning_effort: plan.reasoning_effort,
    prompt: plan.use_random_question ? '' : plan.prompt,
    enabled: plan.enabled,
    interval_minutes: plan.interval_minutes,
    samples: plan.samples,
    max_tokens: plan.max_tokens || 8192,
    use_random_question: plan.use_random_question ?? true,
    candy_enabled: plan.candy_enabled ?? false,
  })
  showEditor.value = true
}
function syncGroupName() {
  const g = groups.value.find((item) => item.id === Number(form.group_id))
  form.group_name = g?.name || ''
}
async function savePlan() {
  if (!form.group_id) {
    appStore.showError('请选择分组')
    return
  }
  savingPlan.value = true
  try {
    syncGroupName()
    const payload = { ...form }
    if (editingId.value) await pelicanAdminAPI.updatePlan(editingId.value, payload)
    else await pelicanAdminAPI.createPlan(payload)
    showEditor.value = false
    plans.value = await pelicanAdminAPI.listPlans()
    appStore.showSuccess('分组测试已保存')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存分组测试失败'))
  } finally {
    savingPlan.value = false
  }
}
async function removePlan(plan: PelicanPlan) {
  if (!window.confirm(`删除分组测试「${plan.group_name || plan.group_id}」？`)) return
  try {
    await pelicanAdminAPI.deletePlan(plan.id)
    plans.value = await pelicanAdminAPI.listPlans()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '删除失败'))
  }
}
async function waitPlanRun(id: number) {
  let failures = 0
  for (let i = 0; i < 200; i++) {
    await new Promise((resolve) => window.setTimeout(resolve, 2000))
    try {
      const st = await pelicanAdminAPI.getPlanRunStatus(id)
      failures = 0
      if (!st.running) return
    } catch {
      failures++
      if (failures >= 5) {
        appStore.showError('运行状态查询失败，请稍后刷新作品列表')
        return
      }
    }
  }
}
async function runPlan(plan: PelicanPlan) {
  if (runningIds.value.has(plan.id)) return
  const next = new Set(runningIds.value)
  next.add(plan.id)
  runningIds.value = next
  try {
    const res = await pelicanAdminAPI.runPlan(plan.id)
    if (res.already_running) {
      appStore.showError('该计划已在运行中')
    } else {
      await waitPlanRun(plan.id)
    }
    plans.value = await pelicanAdminAPI.listPlans()
    works.value = await pelicanAdminAPI.listWorks(500)
    if (!res.already_running) {
      const latest = works.value.find((w) => w.plan_id === plan.id)
      if (latest && latest.status !== 'success') {
        appStore.showError(`运行失败：${latest.error_message || '未知错误'}`)
      } else {
        appStore.showSuccess('运行已完成，作品已刷新')
      }
    }
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '运行失败'))
  } finally {
    const current = new Set(runningIds.value)
    current.delete(plan.id)
    runningIds.value = current
  }
}
async function clearSelfTests() {
  if (!window.confirm('清空全部用户自测记录和自测作品？此操作不可恢复。')) return
  clearingSelfTests.value = true
  try {
    const res = await pelicanAdminAPI.clearSelfTests()
    appStore.showSuccess(`已清空 ${res.deleted_self_tests} 条记录、${res.deleted_works} 件自测作品`)
    works.value = await pelicanAdminAPI.listWorks(500)
    worksPage.value = 1
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '清空失败'))
  } finally {
    clearingSelfTests.value = false
  }
}
async function removeWork(work: PelicanWork) {
  if (!window.confirm('删除这件作品？')) return
  try {
    await pelicanAdminAPI.deleteWork(work.id)
    works.value = works.value.filter((w) => w.id !== work.id)
    if (worksPage.value > totalWorksPages.value) worksPage.value = totalWorksPages.value
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '删除失败'))
  }
}
async function addCandyQuestion() {
  if (!newCandyQuestion.question.trim()) {
    appStore.showError('请填写糖果题')
    return
  }
  addingCandyQuestion.value = true
  try {
    const q = await pelicanAdminAPI.createCandyQuestion(newCandyQuestion.question.trim(), newCandyQuestion.expected_answer.trim() || '21')
    candyQuestions.value.unshift(q)
    newCandyQuestion.question = ''
    appStore.showSuccess('糖果题已添加')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '添加糖果题失败'))
  } finally {
    addingCandyQuestion.value = false
  }
}
async function removeCandyQuestion(q: PelicanCandyQuestion) {
  if (!window.confirm('从糖果题库删除这道题？')) return
  try {
    await pelicanAdminAPI.deleteCandyQuestion(q.id)
    candyQuestions.value = candyQuestions.value.filter((item) => item.id !== q.id)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '删除失败'))
  }
}
function toggleQuestion(id: number) {
  const next = new Set(expandedQuestionIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expandedQuestionIds.value = next
}
watch(questionSearch, () => {
  questionPage.value = 1
})
async function addQuestion() {
  if (!newQuestion.prompt.trim()) {
    appStore.showError('请填写题目提示词')
    return
  }
  addingQuestion.value = true
  try {
    const q = await pelicanAdminAPI.createQuestion(newQuestion.prompt.trim(), newQuestion.criteria.trim())
    questions.value.unshift(q)
    questionPage.value = 1
    newQuestion.prompt = ''
    newQuestion.criteria = ''
    appStore.showSuccess('题目已添加')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '添加题目失败'))
  } finally {
    addingQuestion.value = false
  }
}
async function removeQuestion(q: PelicanQuestion) {
  if (!window.confirm('从题库删除这道题？')) return
  try {
    await pelicanAdminAPI.deleteQuestion(q.id)
    questions.value = questions.value.filter((item) => item.id !== q.id)
    if (questionPage.value > totalQuestionPages.value) questionPage.value = totalQuestionPages.value
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '删除失败'))
  }
}
function formatDuration(ms: number) {
  if (!ms) return '—'
  return ms >= 1000 ? `${(ms / 1000).toFixed(1)}s` : `${ms}ms`
}
function formatTime(value?: string) {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString(undefined, { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

onMounted(loadAll)
</script>

<style scoped>
.pelican-admin { color: #15243a; }
:global(html.dark .pelican-admin) { color: #e2e8f0; }
.pelican-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 14px; border-radius: 22px; border: 1px solid #e0eaed; background: rgba(255,255,255,.8); padding: 20px 22px; box-shadow: 0 8px 24px rgba(39,76,90,.07); }
:global(html.dark .pelican-head) { border-color: rgba(148,163,184,.16); background: rgba(15,23,42,.82); }
.pelican-kicker { font-size: 10px; font-weight: 800; letter-spacing: .18em; color: rgb(var(--c-primary-600, 13 148 136)); }
:global(html.dark .pelican-kicker) { color: rgb(var(--c-primary-300, 94 234 212)); }
.pelican-head h1 { margin: 6px 0 4px; font-size: 24px; font-weight: 800; color: #0f172a; }
:global(html.dark .pelican-head h1) { color: #f8fafc; }
.pelican-head p { margin: 0; color: #64748b; font-size: 13px; }
.pelican-panel { overflow: hidden; border-radius: 20px; border: 1px solid #e0eaed; background: rgba(255,255,255,.82); box-shadow: 0 8px 22px rgba(39,76,90,.06); }
:global(html.dark .pelican-panel) { border-color: rgba(148,163,184,.16); background: rgba(15,23,42,.82); }
.pelican-panel-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; border-bottom: 1px solid #edf2f4; padding: 14px 20px; }
:global(html.dark .pelican-panel-head) { border-color: rgba(148,163,184,.12); }
.pelican-panel-head h2 { margin: 0; font-size: 15px; font-weight: 700; color: #0f172a; }
:global(html.dark .pelican-panel-head h2) { color: #f8fafc; }
.pelican-panel-head p { margin: 3px 0 0; font-size: 12px; color: #64748b; }
.pelican-check { display: flex; align-items: center; gap: 8px; font-size: 13px; color: #334155; }
.pelican-switch-row { display: flex; align-items: center; justify-content: space-between; gap: 10px; border-radius: 12px; border: 1px solid #e8eef0; background: #fbfdfd; padding: 8px 12px; font-size: 12px; font-weight: 600; color: #334155; }
:global(html.dark .pelican-switch-row) { border-color: rgba(148,163,184,.16); background: rgba(255,255,255,.03); color: #cbd5e1; }
:global(html.dark .pelican-check) { color: #cbd5e1; }
.pelican-field { display: flex; flex-direction: column; gap: 5px; font-size: 12px; color: #475569; }
:global(html.dark .pelican-field) { color: #cbd5e1; }
.pelican-badge { display: inline-flex; align-items: center; border-radius: 6px; background: #eef2f4; padding: 3px 7px; color: #64748b; font-size: 10px; font-weight: 600; }
:global(html.dark .pelican-badge) { background: rgba(148,163,184,.14); color: #cbd5e1; }
.pelican-badge.ok { background: #dff7ea; color: #158557; }
.pelican-badge.off { background: #fff0bd; color: #b35b12; }
.works-card { overflow: hidden; border-radius: 14px; border: 1px solid #e3ebee; background: #fff; }
:global(html.dark .works-card) { border-color: rgba(148,163,184,.16); background: rgba(15,23,42,.72); }
.works-preview { position: relative; width: 100%; aspect-ratio: 16 / 9; height: auto; overflow: hidden; border-bottom: 1px solid #eef2f4; background: #fff; padding: 0; }
.works-preview iframe { position: absolute; left: 0; top: 0; width: 300%; height: 300%; border: 0; pointer-events: none; transform: scale(0.333333); transform-origin: top left; }
.works-failed { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; width: 100%; height: 100%; padding: 14px; text-align: center; background: #fff5f5; color: #b91c1c; font-size: 11px; line-height: 1.5; word-break: break-word; }
.works-failed strong { font-size: 13px; }
.works-failed span:last-child { color: #9ca3af; font-size: 10px; }
.pelican-modal { position: fixed; inset: 0; z-index: 100; display: flex; align-items: center; justify-content: center; background: rgba(2,6,23,.65); padding: 18px; }
.pelican-modal-card { width: min(680px, 100%); overflow: hidden; border-radius: 18px; background: #fff; box-shadow: 0 30px 80px rgba(0,0,0,.35); }
:global(html.dark .pelican-modal-card) { background: #0b1220; color: #e2e8f0; }
</style>
