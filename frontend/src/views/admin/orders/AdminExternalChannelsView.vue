<template>
  <AppLayout>
    <div class="space-y-4">
      <div class="card p-4">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h1 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('payment.externalAdmin.title') }}</h1>
            <p class="mt-1 text-sm leading-relaxed text-gray-500 dark:text-gray-400">{{ t('payment.externalAdmin.description') }}</p>
          </div>
          <div class="flex items-center gap-2">
            <button type="button" class="btn btn-secondary" :disabled="loading" @click="loadChannels">
              {{ t('common.refresh') }}
            </button>
            <button type="button" class="btn btn-primary" @click="addChannel">
              {{ t('payment.externalAdmin.addChannel') }}
            </button>
          </div>
        </div>
      </div>

      <div v-if="loading" class="flex justify-center py-12">
        <LoadingSpinner />
      </div>
      <template v-else>
        <div v-if="channels.length === 0" class="card py-12 text-center text-sm text-gray-500 dark:text-gray-400">
          {{ t('payment.externalAdmin.empty') }}
        </div>

        <div v-for="(channel, channelIndex) in channels" :key="channelIndex" class="card space-y-4 p-5">
          <div class="flex items-center justify-between gap-3">
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('payment.externalAdmin.channel') }} #{{ channelIndex + 1 }}
            </h2>
            <button type="button" class="text-sm font-medium text-red-600 hover:underline dark:text-red-400" @click="removeChannel(channelIndex)">
              {{ t('payment.externalAdmin.removeChannel') }}
            </button>
          </div>

          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <label class="block">
              <span class="input-label">{{ t('payment.externalAdmin.channelName') }}</span>
              <input v-model="channel.name" type="text" class="input" />
            </label>
            <label class="block">
              <span class="input-label">{{ t('payment.externalAdmin.sortOrder') }}</span>
              <input v-model.number="channel.sort_order" type="number" class="input" />
            </label>
            <label class="block">
              <span class="input-label">{{ t('payment.externalAdmin.iconUrl') }}</span>
              <input v-model="channel.icon_url" type="url" class="input" placeholder="https://..." />
            </label>
            <label class="block">
              <span class="input-label">{{ t('payment.externalAdmin.orderQueryUrl') }}</span>
              <input v-model="channel.order_query_url" type="url" class="input" placeholder="https://..." />
            </label>
            <label class="block md:col-span-2">
              <span class="input-label">{{ t('payment.externalAdmin.instructions') }}</span>
              <textarea v-model="channel.instructions" class="input min-h-20" rows="2"></textarea>
            </label>
            <label class="inline-flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
              <input v-model="channel.enabled" type="checkbox" class="h-4 w-4" />
              {{ t('payment.externalAdmin.enabled') }}
            </label>
          </div>

          <div class="space-y-3 border-t border-gray-100 pt-4 dark:border-dark-700">
            <div class="flex items-center justify-between gap-2">
              <div>
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.externalAdmin.products') }}</h3>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('payment.externalAdmin.creditAmountHint') }}</p>
              </div>
              <button type="button" class="btn btn-secondary" @click="addProduct(channel)">
                {{ t('payment.externalAdmin.addProduct') }}
              </button>
            </div>

            <div v-if="channel.products.length === 0" class="rounded-lg border border-dashed border-gray-200 p-4 text-center text-xs text-gray-500 dark:border-dark-600 dark:text-gray-400">
              {{ t('payment.externalAdmin.emptyProducts') }}
            </div>

            <div v-for="(product, productIndex) in channel.products" :key="productIndex" class="space-y-3 rounded-lg border border-gray-200 p-4 dark:border-dark-600">
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('payment.externalAdmin.product') }} #{{ productIndex + 1 }}
                </span>
                <button type="button" class="text-xs font-medium text-red-600 hover:underline dark:text-red-400" @click="removeProduct(channel, productIndex)">
                  {{ t('payment.externalAdmin.removeProduct') }}
                </button>
              </div>
              <div class="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-4">
                <label class="block">
                  <span class="input-label">{{ t('payment.externalAdmin.productName') }}</span>
                  <input v-model="product.name" type="text" class="input" />
                </label>
                <label class="block">
                  <span class="input-label">{{ t('payment.externalAdmin.priceLabel') }}</span>
                  <input v-model="product.price_label" type="text" class="input" placeholder="¥50" />
                </label>
                <label class="block">
                  <span class="input-label">{{ t('payment.externalAdmin.creditAmount') }}</span>
                  <input v-model.number="product.credit_amount" type="number" min="0.01" step="0.01" class="input" />
                </label>
                <label class="block">
                  <span class="input-label">{{ t('payment.externalAdmin.sortOrder') }}</span>
                  <input v-model.number="product.sort_order" type="number" class="input" />
                </label>
                <label class="block md:col-span-2 lg:col-span-3">
                  <span class="input-label">{{ t('payment.externalAdmin.purchaseUrl') }}</span>
                  <input v-model="product.purchase_url" type="url" class="input" placeholder="https://..." />
                </label>
                <label class="inline-flex items-center gap-2 self-end pb-1 text-sm text-gray-700 dark:text-gray-300">
                  <input v-model="product.enabled" type="checkbox" class="h-4 w-4" />
                  {{ t('payment.externalAdmin.enabled') }}
                </label>
              </div>
            </div>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('payment.externalAdmin.noDirectPaymentImpact') }}</p>
          <button type="button" class="btn btn-primary" :disabled="saving" @click="saveChannels">
            {{ saving ? t('payment.externalAdmin.saving') : t('payment.externalAdmin.save') }}
          </button>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminPaymentAPI } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { useAppStore } from '@/stores/app'
import type { ExternalRechargeChannel, ExternalRechargeProduct } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

type ProductDraft = ExternalRechargeProduct

type ChannelDraft = Omit<ExternalRechargeChannel, 'icon_url' | 'instructions' | 'order_query_url' | 'products'> & {
  icon_url: string
  instructions: string
  order_query_url: string
  products: ProductDraft[]
}

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const saving = ref(false)
const channels = ref<ChannelDraft[]>([])

function normalizeProduct(product: ExternalRechargeProduct): ProductDraft {
  return {
    name: product.name || '',
    price_label: product.price_label || '',
    credit_amount: Number(product.credit_amount) || 0,
    purchase_url: product.purchase_url || '',
    enabled: !!product.enabled,
    sort_order: Number(product.sort_order) || 0,
  }
}

function normalizeChannel(channel: ExternalRechargeChannel): ChannelDraft {
  return {
    name: channel.name || '',
    enabled: !!channel.enabled,
    icon_url: channel.icon_url || '',
    instructions: channel.instructions || '',
    order_query_url: channel.order_query_url || '',
    sort_order: Number(channel.sort_order) || 0,
    products: (channel.products || []).map(normalizeProduct),
  }
}

function addChannel() {
  channels.value.push({
    name: '',
    enabled: true,
    icon_url: '',
    instructions: '',
    order_query_url: '',
    sort_order: channels.value.length * 10,
    products: [],
  })
}

function removeChannel(index: number) {
  channels.value.splice(index, 1)
}

function addProduct(channel: ChannelDraft) {
  channel.products.push({
    name: '',
    price_label: '',
    credit_amount: 0,
    purchase_url: '',
    enabled: true,
    sort_order: channel.products.length * 10,
  })
}

function removeProduct(channel: ChannelDraft, index: number) {
  channel.products.splice(index, 1)
}

async function loadChannels() {
  loading.value = true
  try {
    const res = await adminPaymentAPI.getExternalChannels()
    channels.value = (res.data || []).map(normalizeChannel)
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

async function saveChannels() {
  saving.value = true
  try {
    const res = await adminPaymentAPI.updateExternalChannels(channels.value)
    channels.value = (res.data || []).map(normalizeChannel)
    appStore.showSuccess(t('payment.externalAdmin.saved'))
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadChannels()
})
</script>
