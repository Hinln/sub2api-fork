<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Header -->
      <section class="card !rounded-3xl !border-0 p-5 shadow-sm ring-1 ring-gray-900/5 dark:ring-dark-700 sm:p-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-0">
            <h1 class="flex items-center gap-2 text-lg font-semibold text-[#18201c] dark:text-white">
              <span class="flex h-9 w-9 items-center justify-center rounded-xl bg-primary-50 text-primary-600 dark:bg-primary-900/20 dark:text-primary-400">
                <Icon name="server" size="md" :stroke-width="2" />
              </span>
              {{ t('accountPool.title') }}
            </h1>
            <p class="mt-2 text-sm text-gray-500 dark:text-dark-400">{{ t('accountPool.subtitle') }}</p>
            <p class="mt-2 flex items-start gap-1.5 text-[13px] text-gray-500 dark:text-dark-400">
              <Icon name="shield" size="sm" class="mt-px shrink-0" />
              <span>{{ t('accountPool.privacy') }}</span>
            </p>
            <p v-if="summary" class="mt-1 text-[13px] text-gray-500 dark:text-dark-400">
              {{ t('accountPool.updatedAt', { time: updatedLabel }) }}
            </p>
          </div>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            <span class="ml-1">{{ t('accountPool.refresh') }}</span>
          </button>
        </div>
      </section>

      <div v-if="error" class="card border border-red-100 p-5 text-sm text-red-600 dark:border-red-900/40 dark:text-red-400">
        {{ t('accountPool.loadFailed') }}
      </div>

      <!-- Overview -->
      <section v-if="summary" class="card !rounded-3xl !border-0 p-5 shadow-sm ring-1 ring-gray-900/5 dark:ring-dark-700 sm:p-6">
        <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)]">
          <div>
            <div class="flex items-center gap-2">
              <span class="h-2.5 w-2.5 rounded-full" :class="overall.dotClass" aria-hidden="true"></span>
              <span class="text-sm font-medium" :class="overall.textClass">{{ overall.label }}</span>
            </div>
            <div class="mt-3 flex items-end gap-2">
              <span class="text-5xl font-bold leading-none tabular-nums text-[#18201c] dark:text-white">{{ overall.rate }}%</span>
              <span class="pb-1 text-[13px] text-gray-500 dark:text-dark-400">{{ t('accountPool.availableRate') }}</span>
            </div>
            <div class="mt-4 h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
              <i class="block h-full rounded-full bg-primary-500 transition-all" :style="{ width: `${overall.rate}%` }" />
            </div>
            <p class="mt-3 text-[13px] text-gray-500 dark:text-dark-400">
              {{ totals.available }} / {{ totals.total }} {{ t('accountPool.available') }}
              <span v-if="totals.rate_limited > 0" class="text-amber-600 dark:text-amber-400">
                · {{ totals.rate_limited }} {{ t('accountPool.rateLimited') }}
              </span>
            </p>
          </div>

          <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div v-for="cell in overviewCells" :key="cell.key" class="rounded-2xl bg-gray-50 p-3 dark:bg-dark-900/40">
              <p class="text-[12.5px] text-gray-500 dark:text-dark-400">{{ cell.label }}</p>
              <p class="mt-1 text-xl font-bold tabular-nums" :class="cell.class">
                {{ cell.value }}
              </p>
            </div>
          </div>
        </div>
      </section>

      <!-- Split by account type -->
      <section class="grid gap-4 md:grid-cols-2">
        <article v-for="card in typeCards" :key="card.type" class="card !rounded-3xl !border-0 p-5 shadow-sm ring-1 ring-gray-900/5 dark:ring-dark-700">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <span class="flex h-8 w-8 items-center justify-center rounded-lg bg-primary-50 text-primary-600 dark:bg-primary-900/20 dark:text-primary-400">
                <Icon :name="card.type === 'oauth' ? 'user' : 'key'" size="sm" :stroke-width="2" />
              </span>
              <div class="min-w-0">
                <h2 class="text-sm font-semibold text-[#18201c] dark:text-white">{{ card.label }}</h2>
                <p class="text-[12.5px] leading-4 text-gray-500 dark:text-dark-400">{{ card.note }}</p>
              </div>
            </div>
            <span class="text-[13px] tabular-nums text-gray-500 dark:text-dark-400">{{ card.rate }}%</span>
          </div>

          <div class="mt-4 flex items-end gap-2">
            <span class="text-3xl font-bold leading-none tabular-nums text-[#18201c] dark:text-white">{{ card.available }}</span>
            <span class="pb-0.5 text-[13px] text-gray-500 dark:text-dark-400">/ {{ card.total }} {{ t('accountPool.available') }}</span>
          </div>

          <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
            <i class="block h-full rounded-full" :class="card.barClass" :style="{ width: `${card.rate}%` }" />
          </div>

          <dl class="mt-4 grid grid-cols-3 gap-2 text-center">
            <div>
              <dt class="text-[12.5px] text-gray-500 dark:text-dark-400">{{ t('accountPool.rateLimited') }}</dt>
              <dd class="text-sm font-semibold tabular-nums text-amber-600 dark:text-amber-400">{{ card.rate_limited }}</dd>
            </div>
            <div>
              <dt class="text-[12.5px] text-gray-500 dark:text-dark-400">{{ t('accountPool.errored') }}</dt>
              <dd class="text-sm font-semibold tabular-nums text-red-600 dark:text-red-400">{{ card.errored }}</dd>
            </div>
            <div>
              <dt class="text-[12.5px] text-gray-500 dark:text-dark-400">{{ t('accountPool.concurrency') }}</dt>
              <dd class="text-sm font-semibold tabular-nums text-gray-700 dark:text-gray-200">{{ card.concurrency }}</dd>
            </div>
          </dl>
        </article>
      </section>

      <!-- Per platform -->
      <section class="space-y-3">
        <div class="flex items-center justify-between px-1">
          <h2 class="text-sm font-semibold text-[#18201c] dark:text-white">{{ t('accountPool.platform') }}</h2>
          <span class="text-[13px] text-gray-500 dark:text-dark-400">{{ summary ? summary.platforms.length : 0 }}</span>
        </div>

        <div v-if="loading && !summary" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <div v-for="i in 3" :key="i" class="h-44 animate-pulse rounded-3xl bg-gray-50 dark:bg-dark-900/30" />
        </div>

        <div v-else-if="!platforms.length" class="card !rounded-3xl !border-0 py-14 text-center text-sm text-gray-500 shadow-sm ring-1 ring-gray-900/5">
          {{ t('accountPool.empty') }}
        </div>

        <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <article v-for="p in platforms" :key="p.platform" class="card !rounded-3xl !border-0 p-5 shadow-sm ring-1 ring-gray-900/5 dark:ring-dark-700">
            <div class="flex items-start justify-between">
              <div class="flex items-center gap-2">
                <span class="h-2.5 w-2.5 rounded-full" :class="p.dotClass" aria-hidden="true"></span>
                <h3 class="text-sm font-semibold text-[#18201c] dark:text-white">{{ p.label }}</h3>
              </div>
              <span class="text-[13px] tabular-nums text-gray-500 dark:text-dark-400">{{ p.rate }}%</span>
            </div>

            <div class="mt-3 flex items-baseline gap-1.5">
              <span class="text-2xl font-bold leading-none tabular-nums text-[#18201c] dark:text-white">{{ p.available }}</span>
              <span class="text-[12.5px] text-gray-500 dark:text-dark-400">/ {{ p.total }}</span>
            </div>

            <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
              <i class="block h-full rounded-full" :class="p.barClass" :style="{ width: `${p.rate}%` }" />
            </div>

            <ul class="mt-4 space-y-1.5">
              <li v-for="st in p.types" :key="st.type" class="flex items-center justify-between text-[13px]">
                <span class="flex items-center gap-1.5 text-gray-500 dark:text-dark-400">
                  <span class="rounded bg-gray-100 px-1.5 py-0.5 text-[11.5px] font-medium text-gray-600 dark:bg-dark-700 dark:text-gray-300">
                    {{ st.type === 'oauth' ? t('accountPool.typeOauth') : t('accountPool.typeApikey') }}
                  </span>
                </span>
                <span class="tabular-nums text-gray-700 dark:text-gray-200">
                  <span class="font-semibold">{{ st.available }}</span>
                  <span class="text-gray-500 dark:text-dark-400"> / {{ st.total }}</span>
                  <span v-if="st.rate_limited > 0" class="ml-1 text-amber-600 dark:text-amber-400">· {{ st.rate_limited }}</span>
                </span>
              </li>
            </ul>

            <div class="mt-3 flex items-center gap-3 border-t border-gray-100 pt-2.5 text-[12.5px] text-gray-500 dark:text-dark-400 dark:border-dark-700">
              <span>{{ t('accountPool.errored') }} {{ p.errored }}</span>
              <span>{{ t('accountPool.concurrency') }} {{ p.concurrency }}</span>
            </div>
          </article>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { getAccountPool, type AccountPoolSummary } from '@/api/accountPool'

const { t } = useI18n()

const summary = ref<AccountPoolSummary | null>(null)
const loading = ref(false)
const error = ref(false)
let timer: number | undefined

const load = async () => {
  loading.value = true
  error.value = false
  try {
    summary.value = await getAccountPool()
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

const updatedLabel = computed(() => {
  if (!summary.value?.generated_at) return '-'
  const d = new Date(summary.value.generated_at)
  return Number.isNaN(d.getTime()) ? '-' : d.toLocaleTimeString()
})

const rateOf = (available: number, total: number) => (total > 0 ? Math.round((available / total) * 100) : 0)

const stateOf = (rate: number, total: number) => {
  if (total === 0) return 'empty'
  if (rate >= 95) return 'ok'
  if (rate >= 60) return 'warn'
  return 'bad'
}

const styleFor = (state: string) => {
  switch (state) {
    case 'ok':
      return { dotClass: 'bg-emerald-500', barClass: 'bg-emerald-500', textClass: 'text-emerald-600 dark:text-emerald-400' }
    case 'warn':
      return { dotClass: 'bg-amber-500', barClass: 'bg-amber-500', textClass: 'text-amber-600 dark:text-amber-400' }
    case 'bad':
      return { dotClass: 'bg-red-500', barClass: 'bg-red-500', textClass: 'text-red-600 dark:text-red-400' }
    default:
      return { dotClass: 'bg-gray-300', barClass: 'bg-gray-300', textClass: 'text-gray-500' }
  }
}

const totals = computed(() => summary.value?.totals ?? { total: 0, available: 0, rate_limited: 0, errored: 0, paused: 0, concurrency: 0 })

const overall = computed(() => {
  const rate = rateOf(totals.value.available, totals.value.total)
  const state = stateOf(rate, totals.value.total)
  const style = styleFor(state)
  const label = state === 'ok' ? t('accountPool.healthOk') : state === 'warn' ? t('accountPool.healthWarn') : state === 'bad' ? t('accountPool.healthBad') : t('accountPool.empty')
  return { rate, label, ...style }
})

const overviewCells = computed(() => [
  { key: 'total', label: t('accountPool.total'), value: totals.value.total, class: 'text-[#18201c] dark:text-white' },
  { key: 'available', label: t('accountPool.available'), value: totals.value.available, class: 'text-emerald-600 dark:text-emerald-400' },
  { key: 'rate_limited', label: t('accountPool.rateLimited'), value: totals.value.rate_limited, class: 'text-amber-600 dark:text-amber-400' },
  { key: 'capacity', label: t('accountPool.capacity'), value: totals.value.concurrency, class: 'text-primary-600 dark:text-primary-400' },
])

const typeCards = computed(() => {
  const types = summary.value?.types ?? []
  return [
    { type: 'oauth', label: t('accountPool.oauthPool'), note: t('accountPool.oauthPoolNote') },
    { type: 'apikey', label: t('accountPool.apikeyPool'), note: t('accountPool.apikeyPoolNote') },
  ].map((meta) => {
    const stat = types.find((x) => x.type === meta.type) ?? { total: 0, available: 0, rate_limited: 0, errored: 0, paused: 0, concurrency: 0 }
    const rate = rateOf(stat.available, stat.total)
    const style = styleFor(stateOf(rate, stat.total))
    return { ...meta, ...stat, rate, ...style }
  })
})

const PLATFORM_LABELS: Record<string, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic',
  gemini: 'Gemini',
  antigravity: 'Antigravity',
  deepseek: 'DeepSeek',
  grok: 'Grok',
  kiro: 'Kiro',
  qwen: 'Qwen',
}

const platforms = computed(() =>
  (summary.value?.platforms ?? []).map((p) => {
    const rate = rateOf(p.available, p.total)
    const style = styleFor(stateOf(rate, p.total))
    return { ...p, label: PLATFORM_LABELS[p.platform] ?? p.platform, rate, ...style }
  })
)

onMounted(() => {
  void load()
  timer = window.setInterval(() => void load(), 30_000)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>
