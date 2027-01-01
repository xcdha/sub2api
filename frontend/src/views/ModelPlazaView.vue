<template>
  <!-- 后台内嵌形态:?embedded=1 且已登录,套完整后台布局 -->
  <AppLayout v-if="isEmbedded">
    <ModelPlazaContent :response="data" :loading="loading" :error="loadFailed" embedded />
  </AppLayout>

  <!-- 独立形态:自带导航条(logo/站名 + 登录/回后台) -->
  <div v-else class="plaza-shell relative min-h-screen overflow-hidden">
    <div class="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
      <div class="plaza-aurora plaza-aurora-a"></div>
      <div class="plaza-aurora plaza-aurora-b"></div>
      <div class="plaza-grid"></div>
      <div class="plaza-vignette"></div>
    </div>
    <div class="relative z-10">
      <PlazaNavBar />
      <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8 lg:py-10">
        <ModelPlazaContent :response="data" :loading="loading" :error="loadFailed" />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import PlazaNavBar from '@/components/modelPlaza/PlazaNavBar.vue'
import ModelPlazaContent from '@/components/modelPlaza/ModelPlazaContent.vue'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

// embedded=1 但未登录(如转发的链接)自动降级为独立形态。
const isEmbedded = computed(() => route.query.embedded === '1' && authStore.isAuthenticated)

const data = ref<ModelPlazaResponse | null>(null)
const loading = ref(true)
const loadFailed = ref(false)

onMounted(async () => {
  // 独立形态导航条需要站点名/Logo;有 __APP_CONFIG__ 注入时同步命中缓存。
  void appStore.fetchPublicSettings()
  try {
    data.value = await getModelPlaza()
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.plaza-shell {
  --plaza-p300: rgb(var(--c-primary-300, 94 234 212));
  --plaza-p400: rgb(var(--c-primary-400, 45 212 191));
  --plaza-p500: rgb(var(--c-primary-500, 20 184 166));
  --plaza-p600: rgb(var(--c-primary-600, 13 148 136));
  --plaza-bg: #f4f7fb;
  --plaza-grid-line: rgba(15, 23, 42, .06);
  --plaza-vignette: radial-gradient(ellipse at 50% 20%, transparent 0%, rgba(244, 247, 251, .35) 72%, #f4f7fb 100%);
  background: var(--plaza-bg);
  transition: background-color .25s ease;
}
:global(html.dark .plaza-shell) {
  --plaza-bg: #060913;
  --plaza-grid-line: rgba(148, 163, 184, .055);
  --plaza-vignette: radial-gradient(ellipse at 50% 20%, transparent 0%, rgba(6, 9, 19, .55) 72%, #060913 100%);
}
.plaza-aurora { position: absolute; border-radius: 999px; filter: blur(90px); opacity: .48; animation: plaza-drift 16s ease-in-out infinite alternate; }
.plaza-aurora-a { width: 520px; height: 520px; right: -140px; top: -200px; background: radial-gradient(circle, color-mix(in srgb, var(--plaza-p500) 40%, transparent), color-mix(in srgb, var(--plaza-p400) 14%, transparent) 55%, transparent 72%); }
.plaza-aurora-b { width: 460px; height: 460px; left: -180px; top: 35%; background: radial-gradient(circle, color-mix(in srgb, var(--plaza-p600) 28%, transparent), color-mix(in srgb, var(--plaza-p400) 8%, transparent) 58%, transparent 74%); animation-delay: -6s; }
.plaza-grid { position: absolute; inset: 0; background-image: linear-gradient(var(--plaza-grid-line) 1px, transparent 1px), linear-gradient(90deg, var(--plaza-grid-line) 1px, transparent 1px); background-size: 72px 72px; mask-image: linear-gradient(to bottom, rgba(0,0,0,.9), transparent 78%); }
.plaza-vignette { position: absolute; inset: 0; background: var(--plaza-vignette); }
@keyframes plaza-drift { from { transform: translate3d(0,0,0) scale(1); } to { transform: translate3d(-24px,18px,0) scale(1.06); } }
</style>
