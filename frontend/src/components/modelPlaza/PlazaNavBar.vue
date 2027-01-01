<template>
  <header class="plaza-nav relative z-30">
    <nav class="mx-auto flex max-w-7xl items-center justify-between gap-3 px-5 py-5 sm:px-8">
      <!-- 左:站点 logo + 名称 -->
      <RouterLink to="/home" class="flex min-w-0 items-center gap-3">
        <template v-if="settings">
          <span class="plaza-logo-wrap">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="min-w-0">
            <span class="plaza-brand-name block truncate text-sm font-semibold tracking-wide sm:text-base">{{ siteName }}</span>
            <span class="plaza-brand-sub hidden text-[10px] uppercase tracking-[0.28em] sm:block">AI GATEWAY</span>
          </span>
        </template>
        <template v-else>
          <span class="h-9 w-9 flex-shrink-0 animate-pulse rounded-xl bg-gray-200 dark:bg-dark-700" aria-hidden="true"></span>
          <span class="h-5 w-28 animate-pulse rounded bg-gray-200 dark:bg-dark-700" aria-hidden="true"></span>
        </template>
      </RouterLink>

      <div class="flex shrink-0 items-center gap-1.5 sm:gap-2.5">
        <LocaleSwitcher />
        <button
          type="button"
          class="plaza-icon-btn"
          :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
          @click="toggleTheme"
        >
          <Icon v-if="isDark" name="sun" size="sm" />
          <Icon v-else name="moon" size="sm" />
        </button>
        <RouterLink
          v-if="isAuthenticated"
          :to="backTarget"
          class="plaza-action-btn"
        >
          {{ t('modelPlaza.nav.backToDashboard') }}
        </RouterLink>
        <RouterLink
          v-else
          :to="{ path: '/login', query: { redirect: '/model-plaza' } }"
          class="plaza-action-btn"
        >
          {{ t('modelPlaza.nav.login') }}
        </RouterLink>
      </div>
    </nav>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { useSiteColorMode } from '@/composables/useSiteTheme'
import { sanitizeUrl } from '@/utils/url'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { isDark, toggle: toggleTheme } = useSiteColorMode()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || '', { allowRelative: true, allowDataUrl: true })
)
const isAuthenticated = computed(() => authStore.isAuthenticated)
const backTarget = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
</script>

<style scoped>
.plaza-nav {
  --plaza-p200: rgb(var(--c-primary-200, 153 246 228));
  --plaza-p300: rgb(var(--c-primary-300, 94 234 212));
  --plaza-p400: rgb(var(--c-primary-400, 45 212 191));
  --plaza-p500: rgb(var(--c-primary-500, 20 184 166));
  --plaza-p600: rgb(var(--c-primary-600, 13 148 136));
  --plaza-border: rgba(15, 23, 42, .10);
  --plaza-surface: rgba(255, 255, 255, .78);
  --plaza-muted: #64748b;
  --plaza-strong: #0f172a;
  --plaza-cta-bg: linear-gradient(135deg, #0f172a, #1e293b);
  --plaza-cta-text: #ffffff;
  color: var(--plaza-strong);
}
:global(html.dark .plaza-nav) {
  --plaza-border: rgba(148, 163, 184, .16);
  --plaza-surface: rgba(255, 255, 255, .035);
  --plaza-muted: #94a3b8;
  --plaza-strong: #f8fafc;
  --plaza-cta-bg: linear-gradient(135deg, #e2e8f0, #ffffff);
  --plaza-cta-text: #0f172a;
}
.plaza-logo-wrap {
  display: flex;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  border: 1px solid color-mix(in srgb, var(--plaza-p500) 28%, transparent);
  background: color-mix(in srgb, var(--plaza-p500) 9%, transparent);
  box-shadow: 0 0 26px color-mix(in srgb, var(--plaza-p500) 16%, transparent);
  padding: 5px;
}
.plaza-brand-name { color: var(--plaza-strong); }
.plaza-brand-sub { color: var(--plaza-p600); opacity: .65; }
:global(html.dark .plaza-brand-sub) { color: var(--plaza-p200); }
.plaza-icon-btn {
  display: inline-flex;
  width: 36px;
  height: 36px;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  border: 1px solid var(--plaza-border);
  background: var(--plaza-surface);
  color: var(--plaza-muted);
  transition: .2s;
}
.plaza-icon-btn:hover {
  color: var(--plaza-strong);
  border-color: color-mix(in srgb, var(--plaza-p500) 36%, transparent);
  background: color-mix(in srgb, var(--plaza-p500) 9%, transparent);
}
.plaza-action-btn {
  display: inline-flex;
  height: 36px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: var(--plaza-cta-bg);
  padding: 0 14px;
  font-size: 12px;
  font-weight: 700;
  color: var(--plaza-cta-text);
  transition: .2s;
}
.plaza-action-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 8px 24px color-mix(in srgb, var(--plaza-p500) 18%, transparent);
}
</style>
