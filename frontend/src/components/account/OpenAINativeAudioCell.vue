<template>
  <div class="inline-flex items-center gap-1 pl-0.5 text-[11px] font-medium leading-4">
    <span :class="color" :title="details" aria-live="polite">
      {{ t(`admin.accounts.openai.nativeAudio.${probing ? 'probing' : status}`) }}
    </span>
    <button
      type="button"
      class="inline-flex h-5 w-5 items-center justify-center rounded text-blue-600 hover:bg-blue-50 disabled:cursor-not-allowed disabled:opacity-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
      :aria-label="buttonTitle"
      :title="buttonTitle"
      :disabled="!!disabledReason"
      @click.stop="confirming = true"
    >
      <Icon name="refresh" size="xs" :class="{ 'animate-spin': probing }" />
    </button>
    <ConfirmDialog
      v-if="confirming"
      :show="true"
      :title="t('admin.accounts.openai.nativeAudio.title')"
      :message="t('admin.accounts.openai.nativeAudio.confirm', { name: account.name, id: account.id })"
      :confirm-text="t('admin.accounts.openai.nativeAudio.probe')"
      @cancel="confirming = false"
      @confirm="confirmProbe"
    />
  </div>
</template>

<script lang="ts">
import { createSharedComposable, useTimestamp } from '@vueuse/core'

// One clock for the visible rows, even when account auto-refresh is off.
const useProbeClock = createSharedComposable(() => useTimestamp({ interval: 5_000 }))
</script>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import type { AccountListItem } from '@/types'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ account: AccountListItem; probing: boolean }>()
const emit = defineEmits<{ probe: [] }>()
const { t } = useI18n()
const now = useProbeClock()
const confirming = ref(false)
const snapshot = computed(() => props.account.extra?.native_audio)
const status = computed(() => {
  const data = snapshot.value
  if (!data?.checked_at || data.status === 'unknown' || data.checked_at * 1000 > now.value + 5_000) return 'unknown'
  if (data.expires_at && data.expires_at * 1000 <= now.value) return 'expired'
  if (data.status === 'supported' && !(data.expires_at && data.expires_at > data.checked_at)) return 'expired'
  if (data.status === 'supported' && data.http_status !== 200) return 'unknown'
  return data.status
})
const color = computed(() => {
  if (!props.probing && status.value === 'supported') return 'text-emerald-600 dark:text-emerald-300'
  if (!props.probing && status.value === 'unsupported') return 'text-rose-600 dark:text-rose-300'
  if (props.probing || status.value === 'unknown') return 'text-gray-500 dark:text-gray-400'
  return 'text-amber-700 dark:text-amber-400'
})
const details = computed(() => {
  const data = snapshot.value
  const lines = ['GPT-6.3 Astra']
  if (data?.checked_at) {
    if (status.value === 'expired') lines.push(t(`admin.accounts.openai.nativeAudio.${data.status}`))
    lines.push(t('admin.accounts.openai.nativeAudio.checkedAt', { time: formatDateTime(new Date(data.checked_at * 1000)) }))
    if (data.expires_at) lines.push(t('admin.accounts.openai.nativeAudio.expiresAt', { time: formatDateTime(new Date(data.expires_at * 1000)) }))
    if (data.http_status) lines.push(`HTTP ${data.http_status}`)
    if (data.latency_ms != null) lines.push(`${data.latency_ms} ms`)
  }
  return lines.join(' · ')
})
const disabledReason = computed(() => {
  const a = props.account
  if (a.status !== 'active' || !a.schedulable ||
      (a.auto_pause_on_expired && a.expires_at && a.expires_at * 1000 <= now.value) ||
      [a.rate_limit_reset_at, a.temp_unschedulable_until, a.overload_until].some(until => until && Date.parse(until) > now.value)) {
    return 'notReady'
  }
  if (props.probing || (snapshot.value?.checked_at && (snapshot.value.checked_at + 30) * 1000 > now.value)) {
    return 'busy'
  }
  return ''
})
const buttonTitle = computed(() => t(`admin.accounts.openai.nativeAudio.${disabledReason.value || 'probe'}`))

function confirmProbe() {
  if (!confirming.value) return
  confirming.value = false
  if (!disabledReason.value) emit('probe')
}
</script>
