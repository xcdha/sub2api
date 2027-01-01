<template>
  <div class="auth-shell relative flex min-h-screen flex-col overflow-hidden">
    <!-- Ambient background -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <div class="auth-aurora auth-aurora-a"></div>
      <div class="auth-aurora auth-aurora-b"></div>
      <div class="auth-grid"></div>
      <div class="auth-vignette"></div>
    </div>

    <!-- Header -->
    <header class="relative z-10">
      <nav class="mx-auto flex max-w-6xl items-center justify-between gap-3 px-5 py-5 sm:px-8">
        <router-link to="/home" class="flex min-w-0 items-center gap-3">
          <span class="auth-logo-wrap">
            <img v-if="settingsLoaded" :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="min-w-0">
            <span class="auth-brand-name block truncate text-sm font-semibold tracking-wide sm:text-base">
              {{ settingsLoaded ? siteName : 'LGAPI' }}
            </span>
            <span class="auth-brand-sub hidden text-[10px] uppercase tracking-[0.28em] sm:block">AI GATEWAY</span>
          </span>
        </router-link>
      </nav>
    </header>

    <!-- Content -->
    <main class="relative z-10 flex flex-1 items-center justify-center px-4 py-8 sm:px-6 sm:py-10">
      <div class="grid w-full max-w-5xl items-center gap-10 lg:grid-cols-[1fr_440px] lg:gap-14">
        <!-- Brand intro -->
        <div class="hidden min-w-0 lg:block">
          <div class="auth-eyebrow">
            <span class="auth-pulse-dot"></span>
            {{ t('home.tags.subscriptionToApi') }}
          </div>
          <h1 class="auth-intro-title">
            <span class="auth-intro-soft">{{ settingsLoaded ? siteName : 'LGAPI' }}</span>
            <span class="auth-intro-gradient">One API, every frontier model.</span>
          </h1>
          <p class="auth-intro-desc">
            {{ siteSubtitle }}
          </p>
          <div class="auth-trust-list">
            <span><i></i>{{ t('home.tags.subscriptionToApi') }}</span>
            <span><i></i>{{ t('home.tags.stickySession') }}</span>
            <span><i></i>{{ t('home.tags.realtimeBilling') }}</span>
          </div>
          <div class="auth-route-strip">
            <span class="auth-model-chip">Claude</span>
            <span class="auth-model-chip">GPT</span>
            <span class="auth-model-chip">Gemini</span>
            <span class="auth-model-chip">Grok</span>
            <span class="auth-model-chip">DeepSeek</span>
            <span class="auth-model-chip auth-model-more">+ 12 models</span>
          </div>
        </div>

        <!-- Auth card -->
        <div class="w-full min-w-0">
          <div class="auth-card">
            <slot />
          </div>

          <div v-if="$slots.footer" class="mt-6 text-center text-sm">
            <slot name="footer" />
          </div>

          <div class="auth-copy mt-7 text-center text-xs">
            &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()
const { t } = useI18n()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-shell {
  --auth-p200: rgb(var(--c-primary-200, 153 246 228));
  --auth-p300: rgb(var(--c-primary-300, 94 234 212));
  --auth-p400: rgb(var(--c-primary-400, 45 212 191));
  --auth-p500: rgb(var(--c-primary-500, 20 184 166));
  --auth-p600: rgb(var(--c-primary-600, 13 148 136));
  --auth-p700: rgb(var(--c-primary-700, 15 118 110));
  --auth-bg: #f4f7fb;
  --auth-text: #0b1220;
  --auth-strong: #0f172a;
  --auth-soft: #334155;
  --auth-muted: #64748b;
  --auth-border: rgba(15, 23, 42, .10);
  --auth-card-bg: linear-gradient(160deg, rgba(255, 255, 255, .94), rgba(248, 250, 252, .82));
  --auth-card-shadow: 0 30px 70px rgba(15, 23, 42, .10), inset 0 1px 0 rgba(255, 255, 255, .9);
  --auth-chip-bg: rgba(15, 23, 42, .04);
  --auth-chip-border: rgba(15, 23, 42, .08);
  --auth-grid-line: rgba(15, 23, 42, .06);
  --auth-vignette: radial-gradient(ellipse at 50% 25%, transparent 0%, rgba(244, 247, 251, .35) 72%, #f4f7fb 100%);
  --auth-title-gradient: linear-gradient(100deg, var(--auth-p700) 0%, var(--auth-p600) 50%, var(--auth-p500) 100%);
  background: var(--auth-bg);
  color: var(--auth-text);
  font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  transition: background-color .25s ease, color .25s ease;
}
:global(html.dark .auth-shell) {
  --auth-bg: #060913;
  --auth-text: #f8fafc;
  --auth-strong: #f8fafc;
  --auth-soft: #cbd5e1;
  --auth-muted: #94a3b8;
  --auth-border: rgba(148, 163, 184, .16);
  --auth-card-bg: linear-gradient(160deg, rgba(15, 23, 42, .9), rgba(8, 13, 26, .82));
  --auth-card-shadow: 0 34px 90px rgba(0, 0, 0, .55), inset 0 1px 0 rgba(255, 255, 255, .08);
  --auth-chip-bg: rgba(255, 255, 255, .04);
  --auth-chip-border: rgba(255, 255, 255, .09);
  --auth-grid-line: rgba(148, 163, 184, .055);
  --auth-vignette: radial-gradient(ellipse at 50% 25%, transparent 0%, rgba(6, 9, 19, .55) 72%, #060913 100%);
  --auth-title-gradient: linear-gradient(100deg, var(--auth-p300) 0%, var(--auth-p400) 48%, var(--auth-p500) 100%);
}
.auth-aurora { position: absolute; border-radius: 999px; filter: blur(90px); opacity: .5; animation: auth-drift 16s ease-in-out infinite alternate; }
.auth-aurora-a { width: 520px; height: 520px; right: -130px; top: -180px; background: radial-gradient(circle, color-mix(in srgb, var(--auth-p500) 42%, transparent), color-mix(in srgb, var(--auth-p400) 14%, transparent) 55%, transparent 72%); }
.auth-aurora-b { width: 460px; height: 460px; left: -180px; bottom: -180px; background: radial-gradient(circle, color-mix(in srgb, var(--auth-p600) 30%, transparent), color-mix(in srgb, var(--auth-p400) 8%, transparent) 58%, transparent 74%); animation-delay: -6s; }
.auth-grid { position: absolute; inset: 0; background-image: linear-gradient(var(--auth-grid-line) 1px, transparent 1px), linear-gradient(90deg, var(--auth-grid-line) 1px, transparent 1px); background-size: 72px 72px; mask-image: linear-gradient(to bottom, rgba(0,0,0,.9), transparent 78%); }
.auth-vignette { position: absolute; inset: 0; background: var(--auth-vignette); }
@keyframes auth-drift { from { transform: translate3d(0,0,0) scale(1); } to { transform: translate3d(-24px,18px,0) scale(1.06); } }

.auth-logo-wrap { display: flex; width: 36px; height: 36px; align-items: center; justify-content: center; border-radius: 12px; border: 1px solid color-mix(in srgb, var(--auth-p500) 28%, transparent); background: color-mix(in srgb, var(--auth-p500) 9%, transparent); box-shadow: 0 0 26px color-mix(in srgb, var(--auth-p500) 16%, transparent); padding: 5px; }
.auth-brand-name { color: var(--auth-strong); }
.auth-brand-sub { color: var(--auth-p700); opacity: .65; }
:global(html.dark .auth-brand-sub) { color: var(--auth-p200); }

.auth-eyebrow { display: inline-flex; align-items: center; gap: 8px; border: 1px solid color-mix(in srgb, var(--auth-p500) 24%, transparent); background: color-mix(in srgb, var(--auth-p500) 8%, transparent); border-radius: 999px; padding: 6px 12px; font-size: 11px; font-weight: 600; letter-spacing: .06em; color: var(--auth-p700); }
:global(html.dark .auth-eyebrow) { color: var(--auth-p200); }
.auth-pulse-dot { width: 6px; height: 6px; border-radius: 999px; background: var(--auth-p500); box-shadow: 0 0 0 4px color-mix(in srgb, var(--auth-p500) 14%, transparent); animation: auth-pulse 2s ease-in-out infinite; }
@keyframes auth-pulse { 50% { box-shadow: 0 0 0 7px color-mix(in srgb, var(--auth-p500) 3%, transparent); opacity: .72; } }
.auth-intro-title { margin-top: 22px; font-size: clamp(2.2rem, 4.8vw, 3.6rem); line-height: .98; letter-spacing: -.055em; font-weight: 800; }
.auth-intro-soft { display: block; color: var(--auth-strong); }
.auth-intro-gradient { display: block; margin-top: 10px; font-size: .48em; line-height: 1.12; letter-spacing: -.035em; background: var(--auth-title-gradient); -webkit-background-clip: text; background-clip: text; color: transparent; }
.auth-intro-desc { margin-top: 20px; max-width: 460px; font-size: 15px; line-height: 1.8; color: var(--auth-muted); white-space: pre-wrap; }
.auth-trust-list { display: flex; flex-wrap: wrap; gap: 14px; margin-top: 26px; font-size: 12px; color: var(--auth-muted); }
.auth-trust-list span { display: inline-flex; align-items: center; gap: 7px; }
.auth-trust-list i { width: 4px; height: 4px; border-radius: 999px; background: var(--auth-p500); }
.auth-route-strip { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 30px; }
.auth-model-chip { border-radius: 999px; border: 1px solid var(--auth-chip-border); background: var(--auth-chip-bg); padding: 5px 11px; font-size: 11px; font-weight: 600; color: var(--auth-soft); }
.auth-model-more { color: var(--auth-muted); font-weight: 500; }

.auth-card { border-radius: 26px; border: 1px solid var(--auth-border); background: var(--auth-card-bg); padding: 30px; box-shadow: var(--auth-card-shadow); backdrop-filter: blur(18px); }
.auth-copy { color: var(--auth-muted); }

@media (max-width: 640px) {
  .auth-card { padding: 24px 20px; border-radius: 22px; }
}
</style>
