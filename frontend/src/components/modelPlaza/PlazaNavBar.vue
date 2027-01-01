<template>
  <header class="plaza-nav sticky top-0 z-30">
    <div class="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-3.5 sm:px-6 lg:px-8">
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

      <!-- 右:登录 / 回到后台 -->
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
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { sanitizeUrl } from '@/utils/url'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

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
  border-bottom: 1px solid rgba(15, 23, 42, .08);
  background: rgba(255, 255, 255, .62);
  color: #0f172a;
  backdrop-filter: blur(18px);
  transition: background-color .25s ease, border-color .25s ease;
}
:global(html.dark .plaza-nav) {
  border-bottom-color: rgba(148, 163, 184, .14);
  background: rgba(6, 9, 19, .62);
  color: #f8fafc;
}
.plaza-logo-wrap {
  display: flex;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  border: 1px solid color-mix(in srgb, rgb(var(--c-primary-500, 20 184 166)) 28%, transparent);
  background: color-mix(in srgb, rgb(var(--c-primary-500, 20 184 166)) 9%, transparent);
  box-shadow: 0 0 26px color-mix(in srgb, rgb(var(--c-primary-500, 20 184 166)) 16%, transparent);
  padding: 5px;
}
.plaza-brand-name { color: inherit; }
.plaza-brand-sub { color: rgb(var(--c-primary-700, 15 118 110)); opacity: .65; }
:global(html.dark .plaza-brand-sub) { color: rgb(var(--c-primary-200, 153 246 228)); }
.plaza-action-btn {
  display: inline-flex;
  height: 36px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: linear-gradient(135deg, rgb(var(--c-primary-400, 45 212 191)), rgb(var(--c-primary-600, 13 148 136)));
  padding: 0 16px;
  font-size: 12px;
  font-weight: 700;
  color: #fff;
  box-shadow: 0 10px 26px color-mix(in srgb, rgb(var(--c-primary-500, 20 184 166)) 26%, transparent);
  transition: transform .2s ease, box-shadow .2s ease;
}
.plaza-action-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 14px 32px color-mix(in srgb, rgb(var(--c-primary-500, 20 184 166)) 34%, transparent);
}
</style>
