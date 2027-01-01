<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="hasHomeContent" class="min-h-screen">
    <!-- iframe mode -->
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <!-- HTML mode - SECURITY: homeContent is admin-only setting, XSS risk is acceptable -->
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- Compact Home Page -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white"
  >
    <header class="border-b border-gray-200 px-4 py-4 sm:px-6 dark:border-dark-800">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-3">
          <img
            :src="siteLogo || '/logo.svg'"
            alt="Logo"
            class="h-9 w-9 shrink-0 rounded-lg object-contain"
          />
          <span class="min-w-0 truncate text-base font-semibold">{{ siteName }}</span>
        </div>
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="md" />
            <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
          </router-link>
          <button
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="md" />
            <Icon v-else name="moon" size="md" />
          </button>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="inline-flex min-h-10 shrink-0 items-center justify-center rounded-lg bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="min-w-0 max-w-2xl text-center">
        <img
          :src="siteLogo || '/logo.svg'"
          alt="Logo"
          class="mx-auto mb-6 h-20 w-20 rounded-2xl object-contain"
        />
        <h1 class="[overflow-wrap:anywhere] text-3xl font-bold md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap [overflow-wrap:anywhere] text-base text-gray-600 dark:text-dark-300">{{ siteSubtitle }}</p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="mt-8 inline-flex min-h-10 items-center justify-center rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-primary-700"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
      </div>
    </main>

    <footer class="min-w-0 border-t border-gray-200 px-4 py-5 text-center text-sm text-gray-500 [overflow-wrap:anywhere] sm:px-6 dark:border-dark-800 dark:text-dark-400">
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <!-- Default Home Page -->
  <div
    v-else
    class="lg-home relative flex min-h-screen flex-col overflow-hidden bg-[#060913] text-white"
  >
    <!-- Ambient background -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <div class="lg-aurora lg-aurora-a"></div>
      <div class="lg-aurora lg-aurora-b"></div>
      <div class="lg-aurora lg-aurora-c"></div>
      <div class="lg-grid"></div>
      <div class="lg-vignette"></div>
    </div>

    <!-- Header -->
    <header class="relative z-20">
      <nav class="mx-auto flex max-w-7xl items-center justify-between gap-3 px-5 py-5 sm:px-8">
        <router-link to="/home" class="flex min-w-0 items-center gap-3">
          <span class="lg-logo-wrap">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="min-w-0">
            <span class="block truncate text-sm font-semibold tracking-wide text-white sm:text-base">{{ siteName }}</span>
            <span class="hidden text-[10px] uppercase tracking-[0.28em] text-cyan-200/50 sm:block">AI GATEWAY</span>
          </span>
        </router-link>

        <div class="flex shrink-0 items-center gap-1.5 sm:gap-2.5">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="lg-icon-btn"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="sm" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="hidden h-9 items-center gap-1.5 rounded-full border border-white/10 bg-white/[0.04] px-3.5 text-xs font-medium text-slate-200 transition hover:border-cyan-300/30 hover:bg-cyan-300/10 hover:text-white sm:inline-flex"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="xs" />
            {{ t('nav.modelPlaza') }}
          </router-link>
          <button
            class="lg-icon-btn"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="sm" />
            <Icon v-else name="moon" size="sm" />
          </button>
          <router-link
            v-if="isAuthenticated"
            :to="dashboardPath"
            class="lg-cta-mini"
          >
            <span class="lg-avatar">{{ userInitial }}</span>
            <span>{{ t('home.dashboard') }}</span>
          </router-link>
          <router-link v-else to="/login" class="lg-cta-mini">
            {{ t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <!-- Main -->
    <main class="relative z-10 flex-1 px-5 pb-16 pt-8 sm:px-8 sm:pt-12">
      <div class="mx-auto max-w-7xl">
        <!-- Hero -->
        <section class="lg-hero">
          <div class="lg-hero-copy">
            <div class="lg-eyebrow">
              <span class="lg-pulse-dot"></span>
              {{ t('home.tags.subscriptionToApi') }}
            </div>
            <h1 class="lg-title">
              <span class="lg-title-soft">{{ siteName }}</span>
              <span class="lg-title-gradient">One API, every frontier model.</span>
            </h1>
            <p class="lg-subtitle">
              {{ siteSubtitle }}
            </p>
            <div class="lg-actions">
              <router-link
                :to="isAuthenticated ? dashboardPath : '/login'"
                class="lg-primary-btn"
              >
                {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
                <Icon name="arrowRight" size="sm" :stroke-width="2" />
              </router-link>
              <router-link
                v-if="showModelPlazaEntry"
                to="/model-plaza"
                class="lg-secondary-btn"
              >
                <Icon name="grid" size="sm" />
                {{ t('nav.modelPlaza') }}
              </router-link>
            </div>
            <div class="lg-trust-row">
              <span><i class="lg-trust-dot"></i>{{ t('home.tags.stickySession') }}</span>
              <span><i class="lg-trust-dot"></i>{{ t('home.tags.realtimeBilling') }}</span>
              <span><i class="lg-trust-dot"></i>{{ t('home.tags.subscriptionToApi') }}</span>
            </div>
          </div>

          <!-- Route visual -->
          <div class="lg-visual">
            <div class="lg-visual-halo"></div>
            <div class="lg-route-card">
              <div class="lg-route-top">
                <span class="lg-live"><i></i>LIVE ROUTING</span>
                <span class="lg-model-pill">claude-opus-5-5</span>
              </div>

              <div class="lg-route-flow">
                <div class="lg-route-stack">
                  <div class="lg-source-chip"><b class="lg-dot-orange"></b>Claude</div>
                  <div class="lg-source-chip"><b class="lg-dot-green"></b>GPT</div>
                  <div class="lg-source-chip"><b class="lg-dot-blue"></b>Gemini</div>
                  <div class="lg-source-chip lg-source-more">+ 12 models</div>
                </div>

                <div class="lg-route-link"><i></i><i></i><i></i></div>

                <div class="lg-core">
                  <div class="lg-core-ring"></div>
                  <img :src="siteLogo || '/logo.svg'" alt="" class="lg-core-logo" />
                  <span class="lg-core-name">{{ siteName }}</span>
                  <span class="lg-core-status">ROUTING</span>
                </div>

                <div class="lg-route-link"><i></i><i></i><i></i></div>

                <div class="lg-route-stack lg-result-stack">
                  <div class="lg-result-chip lg-result-ok"><span>200</span><b>OK</b></div>
                  <div class="lg-result-chip"><span>latency</span><b>0.42s</b></div>
                  <div class="lg-result-chip"><span>cache</span><b>92%</b></div>
                </div>
              </div>

              <div class="lg-route-bottom">
                <div class="lg-meter"><span>smart pool</span><div><i style="width: 78%"></i></div><b>78%</b></div>
                <div class="lg-meter"><span>failover</span><div><i style="width: 96%"></i></div><b>96%</b></div>
              </div>
            </div>
          </div>
        </section>

        <!-- Bento -->
        <section class="lg-bento">
          <article class="lg-bento-card lg-bento-main">
            <div class="lg-card-glow lg-card-glow-cyan"></div>
            <span class="lg-card-index">01 / GATEWAY</span>
            <h2>{{ t('home.features.unifiedGateway') }}</h2>
            <p>{{ t('home.features.unifiedGatewayDesc') }}</p>
            <div class="lg-model-ribbon">
              <span class="lg-ribbon-chip">Claude</span>
              <span class="lg-ribbon-chip">GPT</span>
              <span class="lg-ribbon-chip">Gemini</span>
              <span class="lg-ribbon-chip">Grok</span>
              <span class="lg-ribbon-chip">DeepSeek</span>
              <span class="lg-ribbon-chip">Qwen</span>
              <span class="lg-ribbon-chip">GLM</span>
              <span class="lg-ribbon-chip">Kimi</span>
            </div>
            <div class="lg-orbit">
              <span class="lg-orbit-ring"></span>
              <span class="lg-orbit-core"></span>
              <i class="lg-orbit-dot lg-orbit-dot-a"></i>
              <i class="lg-orbit-dot lg-orbit-dot-b"></i>
              <i class="lg-orbit-dot lg-orbit-dot-c"></i>
            </div>
          </article>

          <article class="lg-bento-card lg-bento-side">
            <div class="lg-card-glow lg-card-glow-violet"></div>
            <span class="lg-card-index">02 / ROUTING</span>
            <h2>{{ t('home.features.multiAccount') }}</h2>
            <p>{{ t('home.features.multiAccountDesc') }}</p>
            <div class="lg-nodes">
              <div class="lg-node-row"><span>pool-a</span><i><b style="width: 82%"></b></i><em>82</em></div>
              <div class="lg-node-row"><span>pool-b</span><i><b style="width: 64%"></b></i><em>64</em></div>
              <div class="lg-node-row"><span>pool-c</span><i><b style="width: 91%"></b></i><em>91</em></div>
            </div>
          </article>

          <article class="lg-bento-card lg-bento-side">
            <div class="lg-card-glow lg-card-glow-emerald"></div>
            <span class="lg-card-index">03 / BILLING</span>
            <h2>{{ t('home.features.balanceQuota') }}</h2>
            <p>{{ t('home.features.balanceQuotaDesc') }}</p>
            <div class="lg-bill">
              <div class="lg-bill-top"><span>today</span><b>$0.42</b></div>
              <svg viewBox="0 0 220 64" class="lg-spark" preserveAspectRatio="none" aria-hidden="true">
                <defs>
                  <linearGradient id="lgSparkFill" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stop-color="#34d399" stop-opacity=".35" />
                    <stop offset="100%" stop-color="#34d399" stop-opacity="0" />
                  </linearGradient>
                </defs>
                <path d="M0,52 C24,46 34,30 56,34 C78,38 84,18 108,22 C132,26 140,8 166,14 C188,19 200,6 220,8 L220,64 L0,64 Z" fill="url(#lgSparkFill)" />
                <path d="M0,52 C24,46 34,30 56,34 C78,38 84,18 108,22 C132,26 140,8 166,14 C188,19 200,6 220,8" fill="none" stroke="#34d399" stroke-width="2.5" stroke-linecap="round" />
              </svg>
              <div class="lg-bill-tags"><span>per request</span><span>cache aware</span><span>quota safe</span></div>
            </div>
          </article>
        </section>
      </div>
    </main>

    <!-- Footer -->
    <footer class="relative z-10 border-t border-white/[0.07] px-5 py-6 sm:px-8">
      <div class="mx-auto flex max-w-7xl flex-col items-center justify-between gap-3 text-xs text-slate-500 sm:flex-row">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <div class="flex items-center gap-5">
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="transition hover:text-slate-200">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer" class="transition hover:text-slate-200">GitHub</a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import { useSiteColorMode } from '@/composables/useSiteTheme'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()

// Site settings - directly from appStore (already initialized from injected config)
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'AI API Gateway Platform')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))

// Check if homeContent is a URL (for iframe display)
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

// Theme
const { isDark, toggle: toggleTheme } = useSiteColorMode()

// GitHub URL
const githubUrl = 'https://github.com/Wei-Shaw/sub2api'

// Auth state
const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true,
)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value),
)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const userInitial = computed(() => {
  const user = authStore.user
  if (!user || !user.email) return ''
  return user.email.charAt(0).toUpperCase()
})

// Current year for footer
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  // Check auth state
  authStore.checkAuth()

  // Ensure public settings are loaded (will use cache if already loaded from injected config)
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
.lg-home {
  font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
}

.lg-aurora {
  position: absolute;
  border-radius: 999px;
  filter: blur(90px);
  opacity: 0.55;
  animation: lg-drift 16s ease-in-out infinite alternate;
}
.lg-aurora-a { width: 520px; height: 520px; right: -120px; top: -180px; background: radial-gradient(circle, rgba(34,211,238,.42), rgba(99,102,241,.16) 55%, transparent 72%); }
.lg-aurora-b { width: 460px; height: 460px; left: -180px; bottom: -180px; background: radial-gradient(circle, rgba(139,92,246,.32), rgba(34,211,238,.08) 58%, transparent 74%); animation-delay: -5s; }
.lg-aurora-c { width: 360px; height: 360px; left: 45%; top: 25%; background: radial-gradient(circle, rgba(16,185,129,.16), transparent 68%); animation-delay: -9s; }
.lg-grid {
  position: absolute; inset: 0;
  background-image: linear-gradient(rgba(148,163,184,.055) 1px, transparent 1px), linear-gradient(90deg, rgba(148,163,184,.055) 1px, transparent 1px);
  background-size: 72px 72px;
  mask-image: linear-gradient(to bottom, rgba(0,0,0,.9), transparent 78%);
}
.lg-vignette { position: absolute; inset: 0; background: radial-gradient(ellipse at 50% 25%, transparent 0%, rgba(6,9,19,.55) 72%, #060913 100%); }
@keyframes lg-drift { from { transform: translate3d(0,0,0) scale(1); } to { transform: translate3d(-24px,18px,0) scale(1.06); } }

.lg-logo-wrap { display: flex; width: 36px; height: 36px; align-items: center; justify-content: center; border-radius: 12px; border: 1px solid rgba(103,232,249,.22); background: rgba(8,145,178,.12); box-shadow: 0 0 26px rgba(34,211,238,.14); padding: 5px; }
.lg-icon-btn { display: inline-flex; width: 36px; height: 36px; align-items: center; justify-content: center; border-radius: 999px; border: 1px solid rgba(255,255,255,.08); background: rgba(255,255,255,.03); color: #94a3b8; transition: .2s; }
.lg-icon-btn:hover { color: #fff; border-color: rgba(103,232,249,.28); background: rgba(34,211,238,.08); }
.lg-cta-mini { display: inline-flex; height: 36px; align-items: center; gap: 8px; border-radius: 999px; background: linear-gradient(135deg, #e2e8f0, #ffffff); padding: 0 14px; font-size: 12px; font-weight: 700; color: #0f172a; transition: .2s; }
.lg-cta-mini:hover { transform: translateY(-1px); box-shadow: 0 8px 24px rgba(255,255,255,.14); }
.lg-avatar { display: inline-flex; width: 24px; height: 24px; align-items: center; justify-content: center; border-radius: 999px; background: linear-gradient(135deg, #22d3ee, #6366f1); color: #fff; font-size: 10px; }

.lg-hero { display: grid; grid-template-columns: minmax(0, 1.05fr) minmax(0, .95fr); align-items: center; gap: 48px; padding: 46px 0 66px; }
.lg-hero-copy { min-width: 0; }
.lg-eyebrow { display: inline-flex; align-items: center; gap: 8px; border: 1px solid rgba(103,232,249,.18); background: rgba(8,145,178,.08); border-radius: 999px; padding: 6px 12px; font-size: 11px; font-weight: 600; letter-spacing: .06em; color: #a5f3fc; }
.lg-pulse-dot { width: 6px; height: 6px; border-radius: 999px; background: #22d3ee; box-shadow: 0 0 0 4px rgba(34,211,238,.12); animation: lg-pulse 2s ease-in-out infinite; }
@keyframes lg-pulse { 50% { box-shadow: 0 0 0 7px rgba(34,211,238,.03); opacity: .72; } }
.lg-title { margin-top: 22px; font-size: clamp(2.5rem, 6vw, 4.6rem); line-height: .98; letter-spacing: -.055em; font-weight: 800; }
.lg-title-soft { display: block; color: #f8fafc; }
.lg-title-gradient { display: block; margin-top: 10px; font-size: .48em; line-height: 1.12; letter-spacing: -.035em; background: linear-gradient(100deg, #67e8f9 0%, #a5b4fc 48%, #f0abfc 100%); -webkit-background-clip: text; background-clip: text; color: transparent; }
.lg-subtitle { margin-top: 22px; max-width: 560px; font-size: 16px; line-height: 1.8; color: #94a3b8; white-space: pre-wrap; }
.lg-actions { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 30px; }
.lg-primary-btn { display: inline-flex; height: 46px; align-items: center; gap: 8px; border-radius: 14px; background: linear-gradient(135deg, #22d3ee, #6366f1); padding: 0 22px; font-size: 14px; font-weight: 700; color: #fff; box-shadow: 0 16px 40px rgba(56,189,248,.22); transition: .2s; }
.lg-primary-btn:hover { transform: translateY(-2px); box-shadow: 0 20px 46px rgba(56,189,248,.3); }
.lg-secondary-btn { display: inline-flex; height: 46px; align-items: center; gap: 8px; border-radius: 14px; border: 1px solid rgba(255,255,255,.12); background: rgba(255,255,255,.035); padding: 0 20px; font-size: 14px; font-weight: 600; color: #e2e8f0; transition: .2s; }
.lg-secondary-btn:hover { border-color: rgba(103,232,249,.3); background: rgba(34,211,238,.07); color: #fff; }
.lg-trust-row { display: flex; flex-wrap: wrap; gap: 16px; margin-top: 28px; font-size: 12px; color: #64748b; }
.lg-trust-row span { display: inline-flex; align-items: center; gap: 7px; }
.lg-trust-dot { width: 4px; height: 4px; border-radius: 999px; background: #22d3ee; }

.lg-visual { position: relative; display: flex; justify-content: flex-end; min-width: 0; }
.lg-visual-halo { position: absolute; inset: 8% 5%; border-radius: 40px; background: radial-gradient(circle at 50% 45%, rgba(34,211,238,.18), rgba(99,102,241,.1) 45%, transparent 72%); filter: blur(26px); }
.lg-route-card { position: relative; width: min(470px, 100%); border-radius: 26px; border: 1px solid rgba(148,163,184,.18); background: linear-gradient(160deg, rgba(15,23,42,.92), rgba(8,13,26,.88)); box-shadow: 0 30px 80px rgba(0,0,0,.5), inset 0 1px 0 rgba(255,255,255,.08); backdrop-filter: blur(18px); padding: 20px; }
.lg-route-top { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.lg-live { display: inline-flex; align-items: center; gap: 7px; font-size: 10px; font-weight: 700; letter-spacing: .16em; color: #67e8f9; }
.lg-live i { width: 6px; height: 6px; border-radius: 999px; background: #34d399; box-shadow: 0 0 0 4px rgba(52,211,153,.12); }
.lg-model-pill { border-radius: 999px; border: 1px solid rgba(255,255,255,.1); background: rgba(255,255,255,.04); padding: 4px 9px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 10px; color: #cbd5e1; }
.lg-route-flow { display: grid; grid-template-columns: 1fr 28px 112px 28px 1fr; align-items: center; gap: 4px; margin-top: 24px; }
.lg-route-stack { display: flex; flex-direction: column; gap: 8px; }
.lg-source-chip { display: flex; align-items: center; gap: 7px; border-radius: 10px; border: 1px solid rgba(255,255,255,.08); background: rgba(255,255,255,.035); padding: 8px 10px; font-size: 11px; font-weight: 600; color: #cbd5e1; }
.lg-source-more { color: #64748b; font-weight: 500; }
.lg-dot-orange, .lg-dot-green, .lg-dot-blue { width: 7px; height: 7px; border-radius: 999px; }
.lg-dot-orange { background: #fb923c; }
.lg-dot-green { background: #4ade80; }
.lg-dot-blue { background: #60a5fa; }
.lg-route-link { display: flex; flex-direction: column; gap: 6px; }
.lg-route-link i { display: block; height: 1px; background: linear-gradient(90deg, rgba(103,232,249,.1), rgba(103,232,249,.65)); position: relative; }
.lg-route-link i::after { content: ""; position: absolute; right: 0; top: -2px; width: 5px; height: 5px; border-radius: 999px; background: #67e8f9; box-shadow: 0 0 8px #22d3ee; }
.lg-core { position: relative; display: flex; flex-direction: column; align-items: center; justify-content: center; min-height: 116px; border-radius: 20px; border: 1px solid rgba(103,232,249,.22); background: radial-gradient(circle at 50% 40%, rgba(34,211,238,.16), rgba(15,23,42,.92) 68%); }
.lg-core-ring { position: absolute; width: 64px; height: 64px; border-radius: 999px; border: 1px solid rgba(103,232,249,.28); box-shadow: 0 0 28px rgba(34,211,238,.16), inset 0 0 24px rgba(34,211,238,.08); }
.lg-core-logo { position: relative; width: 30px; height: 30px; object-fit: contain; }
.lg-core-name { position: relative; margin-top: 6px; max-width: 96px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 10px; font-weight: 700; color: #e2e8f0; }
.lg-core-status { position: relative; margin-top: 2px; font-size: 8px; letter-spacing: .18em; color: #67e8f9; }
.lg-result-stack { align-items: stretch; }
.lg-result-chip { display: flex; align-items: center; justify-content: space-between; gap: 8px; border-radius: 10px; border: 1px solid rgba(255,255,255,.08); background: rgba(255,255,255,.03); padding: 7px 9px; font-size: 9px; color: #64748b; }
.lg-result-chip b { font-size: 10px; color: #cbd5e1; }
.lg-result-ok { border-color: rgba(52,211,153,.25); background: rgba(16,185,129,.1); color: #6ee7b7; }
.lg-result-ok b { color: #a7f3d0; }
.lg-route-bottom { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 20px; padding-top: 14px; border-top: 1px solid rgba(255,255,255,.06); }
.lg-meter { display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: 8px; font-size: 9px; color: #64748b; }
.lg-meter span { text-transform: uppercase; letter-spacing: .08em; }
.lg-meter div { height: 4px; border-radius: 999px; background: rgba(255,255,255,.07); overflow: hidden; }
.lg-meter i { display: block; height: 100%; border-radius: 999px; background: linear-gradient(90deg, #22d3ee, #818cf8); }
.lg-meter b { color: #cbd5e1; font-size: 10px; }

.lg-bento { display: grid; grid-template-columns: minmax(0, 1.28fr) minmax(0, .72fr); gap: 18px; }
.lg-bento-card { position: relative; overflow: hidden; border-radius: 26px; border: 1px solid rgba(148,163,184,.14); background: linear-gradient(155deg, rgba(15,23,42,.72), rgba(8,13,26,.58)); padding: 26px; box-shadow: inset 0 1px 0 rgba(255,255,255,.045); }
.lg-bento-main { grid-row: span 2; min-height: 300px; }
.lg-bento-side { min-height: 150px; }
.lg-card-glow { position: absolute; width: 260px; height: 260px; border-radius: 999px; filter: blur(65px); opacity: .35; pointer-events: none; }
.lg-card-glow-cyan { right: -80px; top: -90px; background: rgba(34,211,238,.35); }
.lg-card-glow-violet { right: -70px; top: -80px; background: rgba(139,92,246,.32); }
.lg-card-glow-emerald { right: -70px; bottom: -90px; background: rgba(16,185,129,.3); }
.lg-card-index { position: relative; font-size: 10px; font-weight: 700; letter-spacing: .18em; color: #67e8f9; }
.lg-bento-card h2 { position: relative; margin-top: 12px; font-size: 20px; font-weight: 700; letter-spacing: -.025em; color: #f8fafc; }
.lg-bento-card p { position: relative; margin-top: 8px; max-width: 520px; font-size: 13px; line-height: 1.75; color: #94a3b8; }
.lg-model-ribbon { position: relative; display: flex; flex-wrap: wrap; gap: 8px; margin-top: 24px; }
.lg-ribbon-chip { border-radius: 999px; border: 1px solid rgba(103,232,249,.16); background: rgba(34,211,238,.06); padding: 5px 11px; font-size: 11px; font-weight: 600; color: #cbd5e1; }
.lg-orbit { position: absolute; right: 24px; bottom: 18px; width: 170px; height: 170px; opacity: .9; }
.lg-orbit-ring { position: absolute; inset: 14px; border-radius: 999px; border: 1px dashed rgba(103,232,249,.24); animation: lg-spin 26s linear infinite; }
.lg-orbit-core { position: absolute; left: 50%; top: 50%; width: 26px; height: 26px; transform: translate(-50%,-50%); border-radius: 999px; background: radial-gradient(circle at 35% 30%, #67e8f9, #6366f1 65%, #1e1b4b); box-shadow: 0 0 32px rgba(34,211,238,.5); }
.lg-orbit-dot { position: absolute; width: 8px; height: 8px; border-radius: 999px; background: #67e8f9; box-shadow: 0 0 12px #22d3ee; }
.lg-orbit-dot-a { left: 16px; top: 48px; }
.lg-orbit-dot-b { right: 22px; top: 36px; background: #a78bfa; box-shadow: 0 0 12px #8b5cf6; }
.lg-orbit-dot-c { left: 60px; bottom: 14px; background: #34d399; box-shadow: 0 0 12px #10b981; }
@keyframes lg-spin { to { transform: rotate(360deg); } }
.lg-nodes { position: relative; display: grid; gap: 10px; margin-top: 22px; }
.lg-node-row { display: grid; grid-template-columns: 56px 1fr 24px; align-items: center; gap: 9px; font-size: 10px; color: #64748b; }
.lg-node-row i { height: 5px; border-radius: 999px; background: rgba(255,255,255,.07); overflow: hidden; }
.lg-node-row b { display: block; height: 100%; border-radius: 999px; background: linear-gradient(90deg, #8b5cf6, #67e8f9); }
.lg-node-row em { font-style: normal; color: #cbd5e1; text-align: right; }
.lg-bill { position: relative; margin-top: 16px; }
.lg-bill-top { display: flex; align-items: baseline; justify-content: space-between; font-size: 10px; color: #64748b; }
.lg-bill-top b { font-size: 18px; color: #a7f3d0; letter-spacing: -.02em; }
.lg-spark { display: block; width: 100%; height: 58px; margin-top: 4px; }
.lg-bill-tags { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 2px; }
.lg-bill-tags span { border-radius: 999px; background: rgba(16,185,129,.08); border: 1px solid rgba(52,211,153,.14); padding: 3px 8px; font-size: 9px; color: #6ee7b7; }

@media (max-width: 1024px) {
  .lg-hero { grid-template-columns: 1fr; gap: 38px; padding-top: 26px; }
  .lg-visual { justify-content: center; }
  .lg-bento { grid-template-columns: 1fr; }
  .lg-bento-main { grid-row: auto; min-height: 0; }
}
@media (max-width: 640px) {
  .lg-route-card { padding: 16px; border-radius: 22px; }
  .lg-route-flow { grid-template-columns: 1fr 18px 88px 18px 1fr; }
  .lg-core { min-height: 98px; border-radius: 16px; }
  .lg-source-chip { padding: 7px 8px; font-size: 10px; }
  .lg-result-chip { padding: 6px; font-size: 8px; }
  .lg-bento-card { padding: 20px; border-radius: 22px; }
  .lg-orbit { width: 120px; height: 120px; right: 8px; bottom: 8px; opacity: .55; }
}
</style>
