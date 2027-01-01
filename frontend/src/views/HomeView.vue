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
    class="lg-home relative flex min-h-screen flex-col overflow-hidden"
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
            <span class="lg-brand-name block truncate text-sm font-semibold tracking-wide sm:text-base">{{ siteName }}</span>
            <span class="lg-brand-sub hidden text-[10px] uppercase tracking-[0.28em] sm:block">AI GATEWAY</span>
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
            class="lg-nav-link hidden h-9 items-center gap-1.5 rounded-full px-3.5 text-xs font-medium transition sm:inline-flex"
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
                    <stop offset="0%" stop-color="var(--lg-p500)" stop-opacity=".32" />
                    <stop offset="100%" stop-color="var(--lg-p500)" stop-opacity="0" />
                  </linearGradient>
                </defs>
                <path d="M0,52 C24,46 34,30 56,34 C78,38 84,18 108,22 C132,26 140,8 166,14 C188,19 200,6 220,8 L220,64 L0,64 Z" fill="url(#lgSparkFill)" />
                <path d="M0,52 C24,46 34,30 56,34 C78,38 84,18 108,22 C132,26 140,8 166,14 C188,19 200,6 220,8" fill="none" stroke="var(--lg-p500)" stroke-width="2.5" stroke-linecap="round" />
              </svg>
              <div class="lg-bill-tags"><span>per request</span><span>cache aware</span><span>quota safe</span></div>
            </div>
          </article>
        </section>
      </div>
    </main>

    <!-- Footer -->
    <footer class="relative z-10 border-t border-white/[0.07] px-5 py-6 sm:px-8">
      <div class="lg-footer-text mx-auto flex max-w-7xl flex-col items-center justify-between gap-3 text-xs sm:flex-row">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <div class="flex items-center gap-5">
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="lg-footer-link transition">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer" class="lg-footer-link transition">GitHub</a>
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
  --lg-p200: rgb(var(--c-primary-200, 153 246 228));
  --lg-p300: rgb(var(--c-primary-300, 94 234 212));
  --lg-p400: rgb(var(--c-primary-400, 45 212 191));
  --lg-p500: rgb(var(--c-primary-500, 20 184 166));
  --lg-p600: rgb(var(--c-primary-600, 13 148 136));
  --lg-p700: rgb(var(--c-primary-700, 15 118 110));
  --lg-bg: #f4f7fb;
  --lg-text: #0b1220;
  --lg-strong: #0f172a;
  --lg-soft: #334155;
  --lg-muted: #64748b;
  --lg-border: rgba(15, 23, 42, .10);
  --lg-border-strong: rgba(15, 23, 42, .16);
  --lg-chip-bg: rgba(15, 23, 42, .04);
  --lg-chip-border: rgba(15, 23, 42, .08);
  --lg-surface: rgba(255, 255, 255, .78);
  --lg-card-bg: linear-gradient(155deg, rgba(255, 255, 255, .92), rgba(248, 250, 252, .72));
  --lg-card-shadow: 0 24px 60px rgba(15, 23, 42, .07), inset 0 1px 0 rgba(255, 255, 255, .9);
  --lg-route-bg: linear-gradient(160deg, rgba(255, 255, 255, .96), rgba(241, 245, 249, .92));
  --lg-route-shadow: 0 30px 70px rgba(15, 23, 42, .12), inset 0 1px 0 #fff;
  --lg-grid-line: rgba(15, 23, 42, .06);
  --lg-vignette: radial-gradient(ellipse at 50% 25%, transparent 0%, rgba(244, 247, 251, .35) 72%, #f4f7fb 100%);
  --lg-cyan: var(--lg-p600);
  --lg-cyan-soft: var(--lg-p700);
  --lg-emerald: var(--lg-p600);
  --lg-title-gradient: linear-gradient(100deg, var(--lg-p700) 0%, var(--lg-p600) 50%, var(--lg-p500) 100%);
  --lg-cta-bg: linear-gradient(135deg, #0f172a, #1e293b);
  --lg-cta-text: #ffffff;
  --lg-glow-opacity: .2;
  --lg-aurora-opacity: .34;
  --lg-core-bg: radial-gradient(circle at 50% 40%, color-mix(in srgb, var(--lg-p400) 18%, transparent), rgba(255, 255, 255, .96) 68%);
  background: var(--lg-bg);
  color: var(--lg-text);
  font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  transition: background-color .25s ease, color .25s ease;
}
:global(html.dark .lg-home) {
  --lg-bg: #060913;
  --lg-text: #f8fafc;
  --lg-strong: #f8fafc;
  --lg-soft: #cbd5e1;
  --lg-muted: #94a3b8;
  --lg-border: rgba(148, 163, 184, .14);
  --lg-border-strong: rgba(148, 163, 184, .22);
  --lg-chip-bg: rgba(255, 255, 255, .035);
  --lg-chip-border: rgba(255, 255, 255, .08);
  --lg-surface: rgba(255, 255, 255, .035);
  --lg-card-bg: linear-gradient(155deg, rgba(15, 23, 42, .72), rgba(8, 13, 26, .58));
  --lg-card-shadow: inset 0 1px 0 rgba(255, 255, 255, .045);
  --lg-route-bg: linear-gradient(160deg, rgba(15, 23, 42, .92), rgba(8, 13, 26, .88));
  --lg-route-shadow: 0 30px 80px rgba(0, 0, 0, .5), inset 0 1px 0 rgba(255, 255, 255, .08);
  --lg-grid-line: rgba(148, 163, 184, .055);
  --lg-vignette: radial-gradient(ellipse at 50% 25%, transparent 0%, rgba(6, 9, 19, .55) 72%, #060913 100%);
  --lg-cyan: var(--lg-p300);
  --lg-cyan-soft: var(--lg-p200);
  --lg-emerald: var(--lg-p300);
  --lg-title-gradient: linear-gradient(100deg, var(--lg-p300) 0%, var(--lg-p400) 48%, var(--lg-p500) 100%);
  --lg-cta-bg: linear-gradient(135deg, #e2e8f0, #ffffff);
  --lg-cta-text: #0f172a;
  --lg-glow-opacity: .35;
  --lg-aurora-opacity: .55;
  --lg-core-bg: radial-gradient(circle at 50% 40%, color-mix(in srgb, var(--lg-p400) 18%, transparent), rgba(15, 23, 42, .92) 68%);
}

.lg-aurora { position: absolute; border-radius: 999px; filter: blur(90px); opacity: var(--lg-aurora-opacity); animation: lg-drift 16s ease-in-out infinite alternate; }
.lg-aurora-a { width: 520px; height: 520px; right: -120px; top: -180px; background: radial-gradient(circle, color-mix(in srgb, var(--lg-p500) 42%, transparent), color-mix(in srgb, var(--lg-p400) 14%, transparent) 55%, transparent 72%); }
.lg-aurora-b { width: 460px; height: 460px; left: -180px; bottom: -180px; background: radial-gradient(circle, color-mix(in srgb, var(--lg-p600) 30%, transparent), color-mix(in srgb, var(--lg-p400) 8%, transparent) 58%, transparent 74%); animation-delay: -5s; }
.lg-aurora-c { width: 360px; height: 360px; left: 45%; top: 25%; background: radial-gradient(circle, color-mix(in srgb, var(--lg-p400) 18%, transparent), transparent 68%); animation-delay: -9s; }
.lg-grid { position: absolute; inset: 0; background-image: linear-gradient(var(--lg-grid-line) 1px, transparent 1px), linear-gradient(90deg, var(--lg-grid-line) 1px, transparent 1px); background-size: 72px 72px; mask-image: linear-gradient(to bottom, rgba(0,0,0,.9), transparent 78%); }
.lg-vignette { position: absolute; inset: 0; background: var(--lg-vignette); }
@keyframes lg-drift { from { transform: translate3d(0,0,0) scale(1); } to { transform: translate3d(-24px,18px,0) scale(1.06); } }

.lg-brand-name { color: var(--lg-strong); }
.lg-brand-sub { color: var(--lg-cyan-soft); opacity: .65; }
.lg-logo-wrap { display: flex; width: 36px; height: 36px; align-items: center; justify-content: center; border-radius: 12px; border: 1px solid color-mix(in srgb, var(--lg-cyan) 28%, transparent); background: color-mix(in srgb, var(--lg-cyan) 9%, transparent); box-shadow: 0 0 26px color-mix(in srgb, var(--lg-cyan) 16%, transparent); padding: 5px; }
.lg-icon-btn { display: inline-flex; width: 36px; height: 36px; align-items: center; justify-content: center; border-radius: 999px; border: 1px solid var(--lg-border); background: var(--lg-surface); color: var(--lg-muted); transition: .2s; }
.lg-icon-btn:hover { color: var(--lg-strong); border-color: color-mix(in srgb, var(--lg-cyan) 36%, transparent); background: color-mix(in srgb, var(--lg-cyan) 9%, transparent); }
.lg-nav-link { border: 1px solid var(--lg-border); background: var(--lg-surface); color: var(--lg-soft); }
.lg-nav-link:hover { border-color: color-mix(in srgb, var(--lg-cyan) 36%, transparent); background: color-mix(in srgb, var(--lg-cyan) 9%, transparent); color: var(--lg-strong); }
.lg-cta-mini { display: inline-flex; height: 36px; align-items: center; gap: 8px; border-radius: 999px; background: var(--lg-cta-bg); padding: 0 14px; font-size: 12px; font-weight: 700; color: var(--lg-cta-text); transition: .2s; }
.lg-cta-mini:hover { transform: translateY(-1px); box-shadow: 0 8px 24px color-mix(in srgb, var(--lg-cyan) 18%, transparent); }
.lg-avatar { display: inline-flex; width: 24px; height: 24px; align-items: center; justify-content: center; border-radius: 999px; background: linear-gradient(135deg, var(--lg-p400), var(--lg-p600)); color: #fff; font-size: 10px; }

.lg-hero { display: grid; grid-template-columns: minmax(0, 1.05fr) minmax(0, .95fr); align-items: center; gap: 48px; padding: 46px 0 66px; }
.lg-hero-copy { min-width: 0; }
.lg-eyebrow { display: inline-flex; align-items: center; gap: 8px; border: 1px solid color-mix(in srgb, var(--lg-cyan) 24%, transparent); background: color-mix(in srgb, var(--lg-cyan) 8%, transparent); border-radius: 999px; padding: 6px 12px; font-size: 11px; font-weight: 600; letter-spacing: .06em; color: var(--lg-cyan-soft); }
.lg-pulse-dot { width: 6px; height: 6px; border-radius: 999px; background: var(--lg-cyan); box-shadow: 0 0 0 4px color-mix(in srgb, var(--lg-cyan) 14%, transparent); animation: lg-pulse 2s ease-in-out infinite; }
@keyframes lg-pulse { 50% { box-shadow: 0 0 0 7px color-mix(in srgb, var(--lg-cyan) 3%, transparent); opacity: .72; } }
.lg-title { margin-top: 22px; font-size: clamp(2.5rem, 6vw, 4.6rem); line-height: .98; letter-spacing: -.055em; font-weight: 800; }
.lg-title-soft { display: block; color: var(--lg-strong); }
.lg-title-gradient { display: block; margin-top: 10px; font-size: .48em; line-height: 1.12; letter-spacing: -.035em; background: var(--lg-title-gradient); -webkit-background-clip: text; background-clip: text; color: transparent; }
.lg-subtitle { margin-top: 22px; max-width: 560px; font-size: 16px; line-height: 1.8; color: var(--lg-muted); white-space: pre-wrap; }
.lg-actions { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 30px; }
.lg-primary-btn { display: inline-flex; height: 46px; align-items: center; gap: 8px; border-radius: 14px; background: linear-gradient(135deg, var(--lg-p400), var(--lg-p600)); padding: 0 22px; font-size: 14px; font-weight: 700; color: #fff; box-shadow: 0 16px 40px color-mix(in srgb, var(--lg-p500) 26%, transparent); transition: .2s; }
.lg-primary-btn:hover { transform: translateY(-2px); box-shadow: 0 20px 46px color-mix(in srgb, var(--lg-p500) 34%, transparent); }
.lg-secondary-btn { display: inline-flex; height: 46px; align-items: center; gap: 8px; border-radius: 14px; border: 1px solid var(--lg-border-strong); background: var(--lg-surface); padding: 0 20px; font-size: 14px; font-weight: 600; color: var(--lg-strong); transition: .2s; }
.lg-secondary-btn:hover { border-color: color-mix(in srgb, var(--lg-cyan) 40%, transparent); background: color-mix(in srgb, var(--lg-cyan) 8%, transparent); }
.lg-trust-row { display: flex; flex-wrap: wrap; gap: 16px; margin-top: 28px; font-size: 12px; color: var(--lg-muted); }
.lg-trust-row span { display: inline-flex; align-items: center; gap: 7px; }
.lg-trust-dot { width: 4px; height: 4px; border-radius: 999px; background: var(--lg-cyan); }

.lg-visual { position: relative; display: flex; justify-content: flex-end; min-width: 0; }
.lg-visual-halo { position: absolute; inset: 8% 5%; border-radius: 40px; background: radial-gradient(circle at 50% 45%, color-mix(in srgb, var(--lg-p500) 22%, transparent), color-mix(in srgb, var(--lg-p400) 10%, transparent) 45%, transparent 72%); filter: blur(26px); }
.lg-route-card { position: relative; width: min(470px, 100%); border-radius: 26px; border: 1px solid var(--lg-border-strong); background: var(--lg-route-bg); box-shadow: var(--lg-route-shadow); backdrop-filter: blur(18px); padding: 20px; }
.lg-route-top { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.lg-live { display: inline-flex; align-items: center; gap: 7px; font-size: 10px; font-weight: 700; letter-spacing: .16em; color: var(--lg-cyan); }
.lg-live i { width: 6px; height: 6px; border-radius: 999px; background: #34d399; box-shadow: 0 0 0 4px rgba(52,211,153,.12); }
.lg-model-pill { border-radius: 999px; border: 1px solid var(--lg-chip-border); background: var(--lg-chip-bg); padding: 4px 9px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 10px; color: var(--lg-soft); }
.lg-route-flow { display: grid; grid-template-columns: 1fr 28px 112px 28px 1fr; align-items: center; gap: 4px; margin-top: 24px; }
.lg-route-stack { display: flex; flex-direction: column; gap: 8px; }
.lg-source-chip { display: flex; align-items: center; gap: 7px; border-radius: 10px; border: 1px solid var(--lg-chip-border); background: var(--lg-chip-bg); padding: 8px 10px; font-size: 11px; font-weight: 600; color: var(--lg-soft); }
.lg-source-more { color: var(--lg-muted); font-weight: 500; }
.lg-dot-orange, .lg-dot-green, .lg-dot-blue { width: 7px; height: 7px; border-radius: 999px; }
.lg-dot-orange { background: #fb923c; }
.lg-dot-green { background: #4ade80; }
.lg-dot-blue { background: #60a5fa; }
.lg-route-link { display: flex; flex-direction: column; gap: 6px; }
.lg-route-link i { display: block; height: 1px; background: linear-gradient(90deg, transparent, color-mix(in srgb, var(--lg-cyan) 70%, transparent)); position: relative; }
.lg-route-link i::after { content: ""; position: absolute; right: 0; top: -2px; width: 5px; height: 5px; border-radius: 999px; background: var(--lg-cyan); box-shadow: 0 0 8px var(--lg-cyan); }
.lg-core { position: relative; display: flex; flex-direction: column; align-items: center; justify-content: center; min-height: 116px; border-radius: 20px; border: 1px solid color-mix(in srgb, var(--lg-cyan) 28%, transparent); background: var(--lg-core-bg); }
.lg-core-ring { position: absolute; width: 64px; height: 64px; border-radius: 999px; border: 1px solid color-mix(in srgb, var(--lg-cyan) 34%, transparent); box-shadow: 0 0 28px color-mix(in srgb, var(--lg-cyan) 18%, transparent), inset 0 0 24px color-mix(in srgb, var(--lg-cyan) 10%, transparent); }
.lg-core-logo { position: relative; width: 30px; height: 30px; object-fit: contain; }
.lg-core-name { position: relative; margin-top: 6px; max-width: 96px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 10px; font-weight: 700; color: var(--lg-strong); }
.lg-core-status { position: relative; margin-top: 2px; font-size: 8px; letter-spacing: .18em; color: var(--lg-cyan); }
.lg-result-stack { align-items: stretch; }
.lg-result-chip { display: flex; align-items: center; justify-content: space-between; gap: 8px; border-radius: 10px; border: 1px solid var(--lg-chip-border); background: var(--lg-chip-bg); padding: 7px 9px; font-size: 9px; color: var(--lg-muted); }
.lg-result-chip b { font-size: 10px; color: var(--lg-soft); }
.lg-result-ok { border-color: rgba(52,211,153,.25); background: rgba(16,185,129,.1); color: #059669; }
.lg-result-ok b { color: #047857; }
:global(html.dark .lg-result-ok) { color: #6ee7b7; }
:global(html.dark .lg-result-ok b) { color: #a7f3d0; }
.lg-route-bottom { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 20px; padding-top: 14px; border-top: 1px solid var(--lg-border); }
.lg-meter { display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: 8px; font-size: 9px; color: var(--lg-muted); }
.lg-meter span { text-transform: uppercase; letter-spacing: .08em; }
.lg-meter div { height: 4px; border-radius: 999px; background: var(--lg-chip-bg); overflow: hidden; }
.lg-meter i { display: block; height: 100%; border-radius: 999px; background: linear-gradient(90deg, var(--lg-p500), var(--lg-p400)); }
.lg-meter b { color: var(--lg-soft); font-size: 10px; }

.lg-bento { display: grid; grid-template-columns: minmax(0, 1.28fr) minmax(0, .72fr); gap: 18px; }
.lg-bento-card { position: relative; overflow: hidden; border-radius: 26px; border: 1px solid var(--lg-border); background: var(--lg-card-bg); padding: 26px; box-shadow: var(--lg-card-shadow); }
.lg-bento-main { grid-row: span 2; min-height: 300px; }
.lg-bento-side { min-height: 150px; }
.lg-card-glow { position: absolute; width: 260px; height: 260px; border-radius: 999px; filter: blur(65px); opacity: var(--lg-glow-opacity); pointer-events: none; }
.lg-card-glow-cyan { right: -80px; top: -90px; background: color-mix(in srgb, var(--lg-p500) 38%, transparent); }
.lg-card-glow-violet { right: -70px; top: -80px; background: color-mix(in srgb, var(--lg-p600) 30%, transparent); }
.lg-card-glow-emerald { right: -70px; bottom: -90px; background: color-mix(in srgb, var(--lg-p400) 28%, transparent); }
.lg-card-index { position: relative; font-size: 10px; font-weight: 700; letter-spacing: .18em; color: var(--lg-cyan); }
.lg-bento-card h2 { position: relative; margin-top: 12px; font-size: 20px; font-weight: 700; letter-spacing: -.025em; color: var(--lg-strong); }
.lg-bento-card p { position: relative; margin-top: 8px; max-width: 520px; font-size: 13px; line-height: 1.75; color: var(--lg-muted); }
.lg-model-ribbon { position: relative; display: flex; flex-wrap: wrap; gap: 8px; margin-top: 24px; }
.lg-ribbon-chip { border-radius: 999px; border: 1px solid color-mix(in srgb, var(--lg-cyan) 20%, transparent); background: color-mix(in srgb, var(--lg-cyan) 7%, transparent); padding: 5px 11px; font-size: 11px; font-weight: 600; color: var(--lg-soft); }
.lg-orbit { position: absolute; right: 24px; bottom: 18px; width: 170px; height: 170px; opacity: .9; }
.lg-orbit-ring { position: absolute; inset: 14px; border-radius: 999px; border: 1px dashed color-mix(in srgb, var(--lg-cyan) 28%, transparent); animation: lg-spin 26s linear infinite; }
.lg-orbit-core { position: absolute; left: 50%; top: 50%; width: 26px; height: 26px; transform: translate(-50%,-50%); border-radius: 999px; background: radial-gradient(circle at 35% 30%, var(--lg-p300), var(--lg-p500) 62%, var(--lg-p700)); box-shadow: 0 0 32px color-mix(in srgb, var(--lg-p400) 50%, transparent); }
.lg-orbit-dot { position: absolute; width: 8px; height: 8px; border-radius: 999px; background: var(--lg-p300); box-shadow: 0 0 12px var(--lg-p400); }
.lg-orbit-dot-a { left: 16px; top: 48px; }
.lg-orbit-dot-b { right: 22px; top: 36px; background: var(--lg-p200); box-shadow: 0 0 12px var(--lg-p300); }
.lg-orbit-dot-c { left: 60px; bottom: 14px; background: var(--lg-p500); box-shadow: 0 0 12px var(--lg-p600); }
@keyframes lg-spin { to { transform: rotate(360deg); } }
.lg-nodes { position: relative; display: grid; gap: 10px; margin-top: 22px; }
.lg-node-row { display: grid; grid-template-columns: 56px 1fr 24px; align-items: center; gap: 9px; font-size: 10px; color: var(--lg-muted); }
.lg-node-row i { height: 5px; border-radius: 999px; background: var(--lg-chip-bg); overflow: hidden; }
.lg-node-row b { display: block; height: 100%; border-radius: 999px; background: linear-gradient(90deg, var(--lg-p600), var(--lg-p300)); }
.lg-node-row em { font-style: normal; color: var(--lg-soft); text-align: right; }
.lg-bill { position: relative; margin-top: 16px; }
.lg-bill-top { display: flex; align-items: baseline; justify-content: space-between; font-size: 10px; color: var(--lg-muted); }
.lg-bill-top b { font-size: 18px; color: var(--lg-emerald); letter-spacing: -.02em; }
.lg-spark { display: block; width: 100%; height: 58px; margin-top: 4px; }
.lg-bill-tags { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 2px; }
.lg-bill-tags span { border-radius: 999px; background: color-mix(in srgb, var(--lg-p500) 9%, transparent); border: 1px solid color-mix(in srgb, var(--lg-p400) 18%, transparent); padding: 3px 8px; font-size: 9px; color: var(--lg-emerald); }
.lg-footer-text { color: var(--lg-muted); }
.lg-footer-link:hover { color: var(--lg-strong); }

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
