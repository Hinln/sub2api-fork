<template>
  <div class="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#fafaf8] p-4 dark:bg-dark-950">
    <!-- Background -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <!-- Single soft brand glow, matching the marketing homepage -->
      <div
        class="absolute -right-32 -top-32 h-[28rem] w-[28rem] rounded-full bg-primary-500/[0.07] blur-3xl"
      ></div>
      <div
        class="absolute -bottom-40 -left-32 h-[26rem] w-[26rem] rounded-full bg-primary-400/[0.05] blur-3xl"
      ></div>

      <!-- Blueprint grid -->
      <div
        class="absolute inset-0 bg-[linear-gradient(rgba(24,32,28,0.04)_1px,transparent_1px),linear-gradient(90deg,rgba(24,32,28,0.04)_1px,transparent_1px)] bg-[size:64px_64px] [mask-image:radial-gradient(ellipse_70%_60%_at_50%_30%,#000_20%,transparent_75%)]"
      ></div>
    </div>

    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-md">
      <!-- Logo/Brand -->
      <div class="mb-8 text-center">
        <!-- Custom Logo or Default Logo -->
        <template v-if="settingsLoaded">
          <div
            class="mb-4 inline-flex h-14 w-14 items-center justify-center overflow-hidden rounded-xl border border-[#e4e7e0] bg-white shadow-sm"
          >
            <img :src="siteLogo || '/logo.svg?v=2'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="mb-1.5 text-[26px] font-bold tracking-tight text-[#18201c] dark:text-white">
            {{ siteName }}
          </h1>
          <p class="text-sm text-[#6f7a72] dark:text-dark-300">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Card Container -->
      <div class="rounded-2xl border border-[#e4e7e0] bg-white p-8 shadow-[0_24px_48px_-32px_rgba(24,32,28,0.35)] dark:border-dark-700 dark:bg-dark-800">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-8 text-center text-xs text-[#8a948c] dark:text-dark-500">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()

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
.text-gradient {
  @apply bg-gradient-to-r from-primary-600 to-primary-500 bg-clip-text text-transparent;
}
</style>
