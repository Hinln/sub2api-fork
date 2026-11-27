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
            :src="siteLogo || '/logo.svg?v=2'"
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
          :src="siteLogo || '/logo.svg?v=2'"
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

  <!-- Default Home Page — light landing -->
        <div v-else class="lp" data-testid="default-home">
    <a class="lp-skip" href="#main">{{ t('home.skipToContent') }}</a>

    <header class="lp-nav" :class="{ 'is-stuck': scrolled }">
      <div class="lp-container lp-nav-inner">
        <router-link to="/" class="lp-brand" :aria-label="siteName">
          <img class="lp-brand-mark" :src="siteLogo || '/logo.svg?v=2'" alt="" />
          <span class="lp-brand-name">{{ siteName }}</span>
        </router-link>

        <nav class="lp-navlinks" :aria-label="siteName">
          <a href="#features">{{ t('home.nav.features') }}</a>
          <a href="#integrate">{{ t('home.nav.integrate') }}</a>
          <a href="#compare">{{ t('home.nav.compare') }}</a>
          <a href="#faq">{{ t('home.nav.faq') }}</a>
        </nav>

        <div class="lp-navactions">
          <button type="button" class="lp-lang" @click="toggleLocale">{{ otherLocaleLabel }}</button>
          <router-link v-if="showModelPlazaEntry" class="lp-ghost lp-hide-sm" to="/model-plaza">
            {{ t('nav.modelPlaza') }}
          </router-link>
          <a v-if="docUrl" class="lp-ghost lp-hide-sm" :href="docUrl" target="_blank" rel="noopener noreferrer">
            {{ t('home.docs') }}
          </a>
          <router-link class="lp-ghost lp-hide-xs" :to="isAuthenticated ? dashboardPath : '/login'">
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
          <router-link v-if="!isAuthenticated" class="lp-btn lp-btn-sm" :to="ctaPath">
            {{ t('home.getStarted') }}
          </router-link>
        </div>
      </div>
    </header>

    <main id="main">
      <!-- Hero -->
      <section class="lp-hero">
        <div class="lp-container lp-hero-grid">
          <div class="lp-hero-copy">
            <h1 class="lp-title">
              <span>{{ t('home.heroLine1') }}</span>
              <span>{{ t('home.heroLine2') }}</span>
            </h1>

            <p class="lp-sub">{{ t('home.heroDescription') }}</p>

            <div class="lp-actions">
              <router-link class="lp-btn" :to="ctaPath">{{ t('home.getStarted') }}</router-link>
              <a v-if="docUrl" class="lp-btn lp-btn-ghost" :href="docUrl" target="_blank" rel="noopener noreferrer">
                {{ t('home.docs') }}
              </a>
              <a v-else class="lp-btn lp-btn-ghost" href="#integrate">{{ t('home.nav.integrate') }}</a>
            </div>

            <ul class="lp-trust">
              <li>{{ t('home.tags.subscriptionToApi') }}</li>
              <li>{{ t('home.tags.stickySession') }}</li>
              <li>{{ t('home.tags.realtimeBilling') }}</li>
            </ul>
          </div>

          <!-- Request-flow card -->
          <aside class="lp-card lp-flow" :aria-label="t('home.features.unifiedGateway')">
            <div class="lp-flow-head">
              <span class="lp-dot lp-dot-live" aria-hidden="true"></span>
              <code>POST /v1/messages</code>
              <span class="lp-flow-code">200</span>
            </div>

            <div class="lp-flow-body">
              <div class="lp-node">
                <span class="lp-node-label">{{ t('home.flow.key') }}</span>
                <code class="lp-node-value">sk-••••••••</code>
              </div>

              <div class="lp-connector" aria-hidden="true"></div>

              <div class="lp-node lp-node-gateway">
                <img class="lp-node-mark" :src="siteLogo || '/logo.svg?v=2'" alt="" />
                <span class="lp-node-name">{{ siteName }}</span>
                <span class="lp-node-badge">/v1</span>
              </div>

              <div class="lp-connector" aria-hidden="true"></div>

              <ul class="lp-lanes">
                <li>
                  <span class="lp-dot" style="--dot: #d97757" aria-hidden="true"></span>
                  Anthropic
                </li>
                <li>
                  <span class="lp-dot" style="--dot: #10a37f" aria-hidden="true"></span>
                  OpenAI
                </li>
                <li>
                  <span class="lp-dot" style="--dot: #4285f4" aria-hidden="true"></span>
                  Gemini
                </li>
                <li>
                  <span class="lp-dot" style="--dot: #4d6bfe" aria-hidden="true"></span>
                  DeepSeek
                </li>
              </ul>
            </div>
          </aside>
        </div>

        <!-- Code window -->
        <div class="lp-container">
          <div class="lp-window">
            <div class="lp-window-bar">
              <span class="lp-traffic" aria-hidden="true"><i></i><i></i><i></i></span>
              <div class="lp-tabs" role="tablist">
                <button
                  type="button"
                  role="tab"
                  :aria-selected="lang === 'curl'"
                  :class="{ 'is-on': lang === 'curl' }"
                  @click="lang = 'curl'"
                >cURL</button>
                <button
                  type="button"
                  role="tab"
                  :aria-selected="lang === 'python'"
                  :class="{ 'is-on': lang === 'python' }"
                  @click="lang = 'python'"
                >Python</button>
              </div>
              <button type="button" class="lp-window-copy" @click="copy(currentSnippet)">
                {{ t('home.steps.copy') }}
              </button>
            </div>

            <pre class="lp-code terminal-container"><code v-html="highlightedCode"></code></pre>
          </div>
        </div>
      </section>

      <!-- Features: bento -->
      <section id="features" class="lp-section lp-section--muted">
        <div class="lp-container">
          <header class="lp-section-head">
            <h2>{{ t('home.featuresTitle') }}</h2>
            <p>{{ t('home.featuresSubtitle') }}</p>
          </header>

          <div class="lp-bento">
            <article class="lp-card lp-card--pad lp-span-7">
              <h3>{{ t('home.features.unifiedGateway') }}</h3>
              <p>{{ t('home.features.unifiedGatewayDesc') }}</p>
              <div class="lp-mini">
                <span class="lp-chip">Anthropic</span>
                <span class="lp-chip">OpenAI</span>
                <span class="lp-chip">Gemini</span>
                <span class="lp-mini-rail" aria-hidden="true"></span>
                <span class="lp-chip lp-chip--solid">/v1</span>
              </div>
            </article>

            <article class="lp-card lp-card--pad lp-span-5">
              <h3>{{ t('home.features.multiAccount') }}</h3>
              <p>{{ t('home.features.multiAccountDesc') }}</p>
              <div class="lp-bars" aria-hidden="true">
                <i style="--w: 92%"></i>
                <i style="--w: 74%"></i>
                <i style="--w: 58%"></i>
                <i style="--w: 36%"></i>
              </div>
            </article>

            <article class="lp-card lp-card--pad lp-span-12 lp-wide">
              <div>
                <h3>{{ t('home.features.balanceQuota') }}</h3>
                <p>{{ t('home.features.balanceQuotaDesc') }}</p>
              </div>
              <div class="lp-spark" aria-hidden="true">
                <i style="--h: 34%"></i>
                <i style="--h: 52%"></i>
                <i style="--h: 41%"></i>
                <i style="--h: 66%"></i>
                <i style="--h: 58%"></i>
                <i style="--h: 82%"></i>
                <i style="--h: 74%"></i>
              </div>
            </article>
          </div>
        </div>
      </section>

      <!-- Integrate -->
      <section id="integrate" class="lp-section">
        <div class="lp-container lp-split">
          <header class="lp-split-head">
            <h2>{{ t('home.steps.title') }}</h2>
            <p>{{ t('home.steps.subtitle') }}</p>

            <div class="lp-endpoint">
              <code>{{ apiBase }}</code>
              <button type="button" class="lp-endpoint-copy" @click="copy(apiBase)">
                {{ t('home.steps.copy') }}
              </button>
            </div>
            <p class="lp-note">{{ t('home.steps.endpointNote') }}</p>
          </header>

          <ol class="lp-steps">
            <li>
              <span class="lp-step-icon" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6">
                  <path d="M12 4v8m0 0 3.2-3.2M12 12 8.8 8.8" stroke-linecap="round" stroke-linejoin="round" />
                  <rect x="4" y="14" width="16" height="6" rx="2" />
                </svg>
              </span>
              <div>
                <h3>{{ t('home.steps.oneTitle') }}</h3>
                <p>{{ t('home.steps.oneDesc') }}</p>
              </div>
            </li>
            <li>
              <span class="lp-step-icon" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6">
                  <circle cx="9" cy="9" r="5" />
                  <path d="M13.2 13.2 20 20" stroke-linecap="round" />
                </svg>
              </span>
              <div>
                <h3>{{ t('home.steps.twoTitle') }}</h3>
                <p>{{ t('home.steps.twoDesc') }}</p>
              </div>
            </li>
            <li>
              <span class="lp-step-icon" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6">
                  <path d="M4 12h16M13 5l7 7-7 7" stroke-linecap="round" stroke-linejoin="round" />
                </svg>
              </span>
              <div>
                <h3>{{ t('home.steps.threeTitle') }}</h3>
                <p>{{ t('home.steps.threeDesc') }}</p>
              </div>
            </li>
          </ol>
        </div>
      </section>

      <!-- Compare -->
      <section id="compare" class="lp-section lp-section--muted">
        <div class="lp-container">
          <header class="lp-section-head">
            <h2>{{ t('home.comparison.title') }}</h2>
            <p>{{ t('home.comparison.subtitle') }}</p>
          </header>

          <div class="lp-card lp-table">
            <div class="lp-tr lp-tr-head" role="row">
              <span role="columnheader">{{ t('home.comparison.headers.feature') }}</span>
              <span role="columnheader">{{ t('home.comparison.headers.official') }}</span>
              <span role="columnheader" class="lp-us">{{ t('home.comparison.headers.us') }}</span>
            </div>
            <div class="lp-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.pricing.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.pricing.official') }}</span>
              <span role="cell" class="lp-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.pricing.us') }}</span>
            </div>
            <div class="lp-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.models.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.models.official') }}</span>
              <span role="cell" class="lp-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.models.us') }}</span>
            </div>
            <div class="lp-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.management.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.management.official') }}</span>
              <span role="cell" class="lp-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.management.us') }}</span>
            </div>
            <div class="lp-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.stability.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.stability.official') }}</span>
              <span role="cell" class="lp-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.stability.us') }}</span>
            </div>
            <div class="lp-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.control.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.control.official') }}</span>
              <span role="cell" class="lp-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.control.us') }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- FAQ -->
      <section id="faq" class="lp-section">
        <div class="lp-container lp-split">
          <header class="lp-split-head">
            <h2>{{ t('home.faq.title') }}</h2>
            <p>{{ t('home.faq.subtitle') }}</p>
          </header>

          <div class="lp-card lp-faq">
            <details>
              <summary>{{ t('home.faq.q1') }}<span aria-hidden="true"></span></summary>
              <p>{{ t('home.faq.a1') }}</p>
            </details>
            <details>
              <summary>{{ t('home.faq.q2') }}<span aria-hidden="true"></span></summary>
              <p>{{ t('home.faq.a2') }}</p>
            </details>
            <details>
              <summary>{{ t('home.faq.q3') }}<span aria-hidden="true"></span></summary>
              <p>{{ t('home.faq.a3') }}</p>
            </details>
            <details>
              <summary>{{ t('home.faq.q4') }}<span aria-hidden="true"></span></summary>
              <p>{{ t('home.faq.a4') }}</p>
            </details>
          </div>
        </div>
      </section>

      <!-- Close -->
      <section class="lp-section lp-section--tight">
        <div class="lp-container">
          <div class="lp-card lp-cta">
            <div>
              <h2>{{ t('home.cta.title') }}</h2>
              <p>{{ t('home.cta.description') }}</p>
            </div>
            <div class="lp-actions">
              <router-link class="lp-btn" :to="isAuthenticated ? dashboardPath : ctaPath">
                {{ isAuthenticated ? t('home.goToDashboard') : t('home.cta.button') }}
              </router-link>
              <router-link class="lp-btn lp-btn-ghost" :to="isAuthenticated ? dashboardPath : '/login'">
                {{ t('home.login') }}
              </router-link>
            </div>
          </div>
        </div>
      </section>
    </main>

    <footer class="lp-footer">
      <div class="lp-container lp-footer-inner">
        <div class="lp-footer-brand">
          <router-link to="/" class="lp-brand">
            <img class="lp-brand-mark" :src="siteLogo || '/logo.svg?v=2'" alt="" />
            <span class="lp-brand-name">{{ siteName }}</span>
          </router-link>
          <p>{{ siteSubtitle }}</p>
        </div>

        <nav class="lp-footer-links" aria-label="Footer">
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
          <a href="#features">{{ t('home.nav.features') }}</a>
          <a href="#faq">{{ t('home.nav.faq') }}</a>
        </nav>
      </div>

      <div class="lp-container lp-footer-legal">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <p>Powered by sub2api · LGPL-3.0</p>
      </div>
    </footer>

    <transition name="lp-fade">
      <div v-if="toast" class="lp-toast" role="status">{{ toast }}</div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { setLocale } from '@/i18n'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t, locale } = useI18n()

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
const registrationEnabled = computed(() => appStore.cachedPublicSettings?.registration_enabled !== false)

// Check if homeContent is a URL (for iframe display)
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

// Theme (kept for the compact layout's toggle)
const isDark = ref(typeof document !== 'undefined' && document.documentElement.classList.contains('dark'))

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
const ctaPath = computed(() => (registrationEnabled.value ? '/register' : '/login'))

// Current year for footer
const currentYear = computed(() => new Date().getFullYear())

// Toggle theme (compact layout only — the landing page is intentionally light)
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}

// Initialize theme
function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (
    savedTheme === 'dark' ||
    (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)
  ) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}

/* ---------- landing page behaviour ---------- */
const lang = ref<'curl' | 'python'>('curl')
const toast = ref('')
const scrolled = ref(false)
const env = import.meta.env as Record<string, string | undefined>

// The public API origin comes from the site settings first (admins configure it
// in 站点设置 → API 基础地址), then the build-time env, then the current origin.
const apiOrigin = computed(() => {
  const configured = String(appStore.cachedPublicSettings?.api_base_url ?? '').trim()
  if (configured) return configured.replace(/\/+$/, '')
  return env.VITE_PUBLIC_API_BASE || (typeof window !== 'undefined' ? window.location.origin : '')
})
const apiBase = computed(() => `${apiOrigin.value}/v1`)

const otherLocaleLabel = computed(() => (locale?.value === 'zh' ? 'EN' : '中文'))

async function toggleLocale() {
  const next = locale?.value === 'zh' ? 'en' : 'zh'
  await setLocale(next)
  window.location.reload()
}

const snippets = computed<Record<'curl' | 'python', string>>(() => ({
  curl: `# Anthropic protocol
curl ${apiBase.value}/messages \\
  -H "x-api-key: $SUB2API_KEY" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "content-type: application/json" \\
  -d '{
    "model": "claude-sonnet-4-5",
    "max_tokens": 512,
    "messages": [{"role": "user", "content": "Hello"}]
  }'`,
  python: `from anthropic import Anthropic

client = Anthropic(
    base_url="${apiOrigin.value}",
    api_key="sk-...",
)

msg = client.messages.create(
    model="claude-sonnet-4-5",
    max_tokens=512,
    messages=[{"role": "user", "content": "Hello"}],
)
print(msg.content[0].text)`,
}))

const currentSnippet = computed(() => snippets.value[lang.value])

const TOKEN_RE = /(#.*$)|("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*')|\b(curl|from|import|print|client|msg)\b|(\b\d+\b)/gm

function escapeHtml(value: string): string {
  return value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

const highlightedCode = computed(() => {
  const raw = currentSnippet.value
  let out = ''
  let last = 0
  let match: RegExpExecArray | null
  TOKEN_RE.lastIndex = 0
  while ((match = TOKEN_RE.exec(raw)) !== null) {
    out += escapeHtml(raw.slice(last, match.index))
    const cls = match[1] ? 'lp-tok-com' : match[2] ? 'lp-tok-str' : match[3] ? 'lp-tok-kw' : 'lp-tok-num'
    out += `<span class="${cls}">${escapeHtml(match[0])}</span>`
    last = match.index + match[0].length
  }
  out += escapeHtml(raw.slice(last))
  return out
})

let toastTimer: ReturnType<typeof setTimeout> | undefined

async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    const area = document.createElement('textarea')
    area.value = text
    area.style.position = 'fixed'
    area.style.opacity = '0'
    document.body.appendChild(area)
    area.select()
    document.execCommand('copy')
    document.body.removeChild(area)
  }
  toast.value = t('home.steps.copied')
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toast.value = '' }, 1800)
}

function onScroll() {
  scrolled.value = window.scrollY > 8
}

onMounted(() => {
  // Check auth state
  authStore.checkAuth()

  // Ensure public settings are loaded (will use cache if already loaded from injected config)
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }

  // The landing page is light-only: initialise the theme only for the compact layout.
  if (compactHomeEnabled.value) {
    initTheme()
  }

  window.addEventListener('scroll', onScroll, { passive: true })
  onScroll()
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  clearTimeout(toastTimer)
})
</script>

<style scoped>
/* =========================================================
   Vexlune Hub — enterprise developer landing
   Neutral surfaces, one low-saturation indigo accent,
   12-column grid, 16px cards, 1px hairlines, soft shadows.
   ========================================================= */
.lp {
  --bg: #fafafa;
  --surface: #ffffff;
  --surface-2: #f4f4f6;
  --border: rgba(0, 0, 0, 0.08);
  --border-strong: rgba(0, 0, 0, 0.12);
  --ink: #17171a;
  --ink-2: #5b5b66;
  --ink-3: #8a8a94;
  --accent: #4b48c9;
  --accent-soft: #eeeefb;
  --positive: #0e7c66;
  --shadow: 0 4px 24px rgba(0, 0, 0, 0.04);
  --shadow-hover: 0 8px 32px rgba(0, 0, 0, 0.07);
  --r-card: 16px;
  --r-control: 12px;
  --r-chip: 8px;

  --container: 1120px;
  --gutter: clamp(20px, 4vw, 40px);
  --grid-gap: 24px;

  position: relative;
  min-height: 100vh;
  background: var(--bg);
  color: var(--ink);
  color-scheme: light;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Inter, 'PingFang SC', 'Microsoft YaHei', sans-serif;
  font-size: 15.5px;
  line-height: 1.65;
  -webkit-font-smoothing: antialiased;
  overflow-x: hidden;
}

.lp *,
.lp *::before,
.lp *::after { box-sizing: border-box; }
.lp :where(h1, h2, h3, p) { margin: 0; }
.lp :where(ul, ol) { margin: 0; padding: 0; list-style: none; }
.lp a { color: inherit; text-decoration: none; }
.lp button { font: inherit; color: inherit; background: none; border: 0; cursor: pointer; }
.lp code, .lp pre { font-family: ui-monospace, SFMono-Regular, 'SF Mono', Menlo, Consolas, monospace; }
.lp :focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
  border-radius: 4px;
}

.lp-skip {
  position: absolute;
  left: -9999px;
  top: 12px;
  padding: 10px 16px;
  background: var(--ink);
  color: #ffffff;
  border-radius: var(--r-control);
  font-size: 13px;
  z-index: 80;
}
.lp-skip:focus { left: 12px; }

.lp-container {
  width: min(var(--container), 100% - var(--gutter) * 2);
  margin-inline: auto;
}

/* ---------------- nav ---------------- */
.lp-nav {
  position: sticky;
  top: 0;
  z-index: 40;
  background: var(--bg);
  border-bottom: 1px solid transparent;
  transition: border-color 0.18s ease;
}
.lp-nav.is-stuck { border-bottom-color: var(--border); }

.lp-nav-inner {
  display: flex;
  align-items: center;
  gap: 28px;
  height: 64px;
}

.lp-brand { display: inline-flex; align-items: center; gap: 10px; }
.lp-brand-mark { width: 22px; height: 22px; object-fit: contain; display: block; }
.lp-brand-name { font-size: 0.95rem; font-weight: 600; letter-spacing: -0.01em; }

.lp-navlinks { display: flex; align-items: center; gap: 24px; }
.lp-navlinks a { font-size: 0.9rem; color: var(--ink-2); transition: color 0.15s ease; }
.lp-navlinks a:hover { color: var(--ink); }

.lp-navactions { display: flex; align-items: center; gap: 12px; margin-left: auto; }
.lp button.lp-lang { font-size: 0.82rem; color: var(--ink-2); padding: 6px; }
.lp-lang:hover { color: var(--ink); }

.lp-ghost {
  display: inline-flex;
  align-items: center;
  height: 36px;
  padding: 0 12px;
  font-size: 0.88rem;
  color: var(--ink-2);
  border-radius: var(--r-chip);
  transition: color 0.15s ease, background-color 0.15s ease;
}
.lp-ghost:hover { color: var(--ink); background: var(--surface-2); }

/* ---------------- buttons ---------------- */
.lp-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 44px;
  padding: 0 20px;
  border-radius: var(--r-control);
  background: var(--ink);
  color: #ffffff;
  font-size: 0.92rem;
  font-weight: 500;
  border: 1px solid var(--ink);
  transition: transform 0.18s cubic-bezier(0.2, 0, 0, 1), box-shadow 0.18s ease, background-color 0.18s ease;
}
.lp-btn:hover { background: #000; box-shadow: 0 4px 14px rgba(0, 0, 0, 0.16); transform: translateY(-1px); }
.lp-btn:active { transform: translateY(0); box-shadow: none; }
.lp-btn-sm { height: 36px; padding: 0 14px; font-size: 0.86rem; }

.lp-btn-ghost {
  background: var(--surface);
  color: var(--ink);
  border-color: var(--border-strong);
  box-shadow: var(--shadow);
}
.lp-btn-ghost:hover { background: var(--surface); border-color: var(--border-strong); box-shadow: var(--shadow-hover); }
.lp a.lp-btn { color: #ffffff; }
.lp a.lp-btn-ghost { color: var(--ink); }

/* ---------------- hero ---------------- */
.lp-hero { padding: clamp(56px, 7vw, 96px) 0 clamp(56px, 6vw, 80px); }

.lp-hero-grid {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: var(--grid-gap);
  align-items: center;
}

.lp-hero-copy {
  grid-column: 1 / span 6;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.lp-title {
  font-size: clamp(2.5rem, 4.2vw, 3.75rem);
  line-height: 1.08;
  letter-spacing: -0.03em;
  font-weight: 600;
  color: var(--ink);
  text-wrap: balance;
}
.lp-title span { display: block; }

.lp-sub {
  font-size: 18px;
  line-height: 1.65;
  color: var(--ink-2);
  max-width: 44ch;
}

.lp-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }

.lp-trust {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 20px;
  font-size: 13px;
  color: var(--ink-3);
}
.lp-trust li { display: inline-flex; align-items: center; gap: 8px; }
.lp-trust li::before {
  content: "";
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--border-strong);
}

/* ---------------- request-flow card ---------------- */
.lp-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--r-card);
  box-shadow: var(--shadow);
  transition: transform 0.18s cubic-bezier(0.2, 0, 0, 1), box-shadow 0.18s ease, border-color 0.18s ease;
}
.lp-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-hover);
  border-color: var(--border-strong);
}
.lp-card--pad { padding: 24px; }

.lp-flow { grid-column: 8 / span 5; padding: 20px; }

.lp-flow-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--border);
  font-size: 12.5px;
  color: var(--ink-3);
}
.lp-flow-head code { font-size: 12.5px; color: var(--ink-2); margin-right: auto; }
.lp-flow-code { color: var(--positive); font-weight: 500; }

.lp-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--dot, var(--border-strong));
  flex: none;
}
.lp-dot-live { background: var(--positive); box-shadow: 0 0 0 3px rgba(14, 124, 102, 0.12); }

.lp-flow-body {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  padding-top: 18px;
}
.lp-connector {
  align-self: center;
  width: 1px;
  height: 16px;
  background: var(--border-strong);
}

.lp-node {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--r-control);
  background: var(--surface);
}
.lp-node-label { font-size: 12.5px; color: var(--ink-2); }
.lp-node-value { font-size: 12.5px; color: var(--ink-2); }

.lp-node-gateway {
  justify-content: flex-start;
  background: var(--surface-2);
  border-color: var(--border);
}
.lp-node-mark { width: 18px; height: 18px; object-fit: contain; }
.lp-node-name { font-size: 13.5px; font-weight: 600; }
.lp-node-badge {
  margin-left: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  color: var(--accent);
  background: var(--accent-soft);
  padding: 2px 8px;
  border-radius: 999px;
}

.lp-lanes { display: flex; flex-wrap: wrap; gap: 8px; }
.lp-lanes li {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border: 1px solid var(--border);
  border-radius: var(--r-chip);
  font-size: 12.5px;
  color: var(--ink-2);
  background: var(--surface);
}

/* ---------------- code window ---------------- */
.lp-window {
  margin-top: clamp(40px, 5vw, 64px);
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.08);
  background: #0e0e10;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.12);
}

.lp-window-bar {
  display: flex;
  align-items: center;
  gap: 16px;
  height: 44px;
  padding: 0 14px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}
.lp-traffic { display: flex; gap: 7px; }
.lp-traffic i { width: 11px; height: 11px; border-radius: 50%; display: block; }
.lp-traffic i:nth-child(1) { background: #ff5f57; }
.lp-traffic i:nth-child(2) { background: #febc2e; }
.lp-traffic i:nth-child(3) { background: #28c840; }

.lp-tabs { display: flex; gap: 2px; }
.lp-tabs button {
  height: 28px;
  padding: 0 10px;
  border-radius: 6px;
  font-size: 12.5px;
  color: rgba(255, 255, 255, 0.55);
  transition: color 0.15s ease, background-color 0.15s ease;
}
.lp-tabs button:hover { color: #ffffff; background: rgba(255, 255, 255, 0.06); }
.lp-tabs button.is-on { color: #ffffff; background: rgba(255, 255, 255, 0.1); }

.lp button.lp-window-copy {
  margin-left: auto;
  height: 28px;
  padding: 0 10px;
  border-radius: 6px;
  font-size: 12.5px;
  color: rgba(255, 255, 255, 0.88);
  border: 1px solid rgba(255, 255, 255, 0.18);
  transition: color 0.15s ease, background-color 0.15s ease;
}
.lp-window-copy:hover { color: #ffffff; background: rgba(255, 255, 255, 0.08); }

.lp-code {
  margin: 0;
  padding: 20px 22px;
  overflow-x: auto;
  font-size: 13px;
  line-height: 1.7;
  color: #e6e6e6;
  tab-size: 2;
}
.lp-code code { white-space: pre; }
.lp-tok-com { color: #7c8199; }
.lp-tok-str { color: #9fe3b6; }
.lp-tok-kw { color: #a8b6ff; }
.lp-tok-num { color: #ffd48a; }

/* ---------------- sections ---------------- */
.lp-section { padding: clamp(64px, 8vw, 104px) 0; }
.lp-section--muted { background: var(--surface-2); }
.lp-section--tight { padding: clamp(40px, 5vw, 64px) 0 clamp(56px, 7vw, 88px); }

.lp-section-head {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: clamp(32px, 4vw, 48px);
  max-width: 56ch;
}
.lp-section-head h2,
.lp-split-head h2 {
  font-size: clamp(1.75rem, 2.6vw, 2.25rem);
  line-height: 1.2;
  letter-spacing: -0.02em;
  font-weight: 600;
}
.lp-section-head p,
.lp-split-head p {
  font-size: 16px;
  color: var(--ink-2);
  max-width: 52ch;
}

/* ---------------- bento ---------------- */
.lp-bento {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 20px;
}
.lp-span-7 { grid-column: span 7; }
.lp-span-5 { grid-column: span 5; }
.lp-span-12 { grid-column: span 12; }

.lp-bento h3 { font-size: 17px; font-weight: 600; letter-spacing: -0.01em; }
.lp-bento p { margin-top: 8px; font-size: 15px; color: var(--ink-2); max-width: 46ch; }

.lp-mini {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 24px;
  flex-wrap: wrap;
  min-height: 64px;
  padding-top: 24px;
  border-top: 1px solid var(--border);
}
.lp-chip {
  display: inline-flex;
  align-items: center;
  height: 30px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: var(--r-chip);
  font-size: 12.5px;
  color: var(--ink-2);
  background: var(--surface);
}
.lp-chip--solid { color: var(--accent); border-color: transparent; background: var(--accent-soft); font-weight: 600; }
.lp-mini-rail {
  flex: 1;
  min-width: 24px;
  height: 1px;
  background: var(--border-strong);
}

.lp-bars {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 28px;
  padding-top: 24px;
  border-top: 1px solid var(--border);
}
.lp-bars i {
  display: block;
  width: var(--w);
  height: 8px;
  border-radius: 999px;
  background: var(--accent-soft);
}
.lp-bars i:first-child { background: var(--accent); opacity: 0.85; }

.lp-wide { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 32px; align-items: center; }
.lp-spark {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  height: 96px;
  padding-top: 8px;
}
.lp-spark i {
  flex: 1;
  height: var(--h);
  border-radius: 6px 6px 2px 2px;
  background: var(--accent-soft);
}
.lp-spark i:nth-last-child(2) { background: var(--accent); opacity: 0.8; }

/* ---------------- split sections ---------------- */
.lp-split {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: var(--grid-gap);
  align-items: start;
}
.lp-split-head {
  grid-column: 1 / span 4;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.lp-endpoint {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  padding: 8px 8px 8px 12px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--r-control);
  box-shadow: var(--shadow);
}
.lp-endpoint code { font-size: 13px; color: var(--ink-2); flex: 1; overflow: hidden; text-overflow: ellipsis; }
.lp button.lp-endpoint-copy {
  height: 28px;
  padding: 0 10px;
  border-radius: 8px;
  font-size: 12.5px;
  color: var(--accent);
  background: var(--accent-soft);
  transition: background-color 0.15s ease;
}
.lp-endpoint-copy:hover { background: #e4e4f8; }
.lp-note { font-size: 13px; color: var(--ink-3); }

/* ---------------- steps ---------------- */
.lp-steps {
  grid-column: 6 / span 7;
  display: flex;
  flex-direction: column;
}
.lp-steps li {
  display: grid;
  grid-template-columns: 40px minmax(0, 1fr);
  gap: 16px;
  padding: 20px 0;
  border-top: 1px solid var(--border);
}
.lp-steps li:last-child { border-bottom: 1px solid var(--border); }
.lp-step-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
}
.lp-step-icon svg { width: 20px; height: 20px; }
.lp-steps h3 { font-size: 16px; font-weight: 600; }
.lp-steps p { margin-top: 4px; font-size: 15px; color: var(--ink-2); }

/* ---------------- table ---------------- */
.lp-table { overflow: hidden; padding: 0; }
.lp-tr {
  display: grid;
  grid-template-columns: minmax(120px, 1.1fr) minmax(120px, 1fr) minmax(130px, 1.15fr);
  gap: 16px;
  align-items: center;
  min-height: 56px;
  padding: 0 24px;
  font-size: 14.5px;
  color: var(--ink-2);
  border-bottom: 1px solid var(--border);
}
.lp-tr:last-child { border-bottom: 0; }
.lp-tr > span:first-child { color: var(--ink); }
.lp-tr-head {
  background: var(--surface-2);
  font-size: 12.5px;
  color: var(--ink-3);
  min-height: 48px;
}
.lp-us {
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 500;
  align-self: stretch;
  display: flex;
  align-items: center;
  margin: 0 -24px;
  padding: 0 24px;
}
.lp-tr-head .lp-us { color: var(--accent); font-weight: 500; }

/* ---------------- faq ---------------- */
.lp-faq { grid-column: 6 / span 7; padding: 4px 24px; }
.lp-faq details { border-bottom: 1px solid var(--border); }
.lp-faq details:last-child { border-bottom: 0; }
.lp-faq summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 18px 0;
  cursor: pointer;
  list-style: none;
  font-size: 16px;
  font-weight: 500;
}
.lp-faq summary::-webkit-details-marker { display: none; }
.lp-faq summary span {
  position: relative;
  width: 14px;
  height: 14px;
  flex: none;
}
.lp-faq summary span::before,
.lp-faq summary span::after {
  content: "";
  position: absolute;
  left: 1px;
  top: 6px;
  width: 12px;
  height: 1.5px;
  border-radius: 2px;
  background: var(--ink-3);
  transition: transform 0.18s ease;
}
.lp-faq summary span::after { transform: rotate(90deg); }
.lp-faq details[open] summary span::after { transform: rotate(0deg); }
.lp-faq details p { padding: 0 0 18px; font-size: 15px; color: var(--ink-2); max-width: 64ch; }

/* ---------------- cta ---------------- */
.lp-cta {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr);
  gap: 32px;
  align-items: center;
  padding: clamp(28px, 4vw, 48px);
}
.lp-cta h2 {
  font-size: clamp(1.6rem, 2.6vw, 2.15rem);
  line-height: 1.2;
  letter-spacing: -0.02em;
  font-weight: 600;
}
.lp-cta p { margin-top: 10px; font-size: 16px; color: var(--ink-2); max-width: 46ch; }
.lp-cta .lp-actions { justify-content: flex-end; }

/* ---------------- footer ---------------- */
.lp-footer {
  border-top: 1px solid var(--border);
  padding: clamp(36px, 5vw, 56px) 0 24px;
  background: var(--bg);
}
.lp-footer-inner {
  display: flex;
  justify-content: space-between;
  gap: 40px;
  flex-wrap: wrap;
}
.lp-footer-brand { display: flex; flex-direction: column; gap: 10px; }
.lp-footer-brand p { font-size: 13.5px; color: var(--ink-3); max-width: 34ch; }
.lp-footer-links { display: flex; flex-wrap: wrap; gap: 24px; align-items: flex-start; }
.lp-footer-links a { font-size: 13.5px; color: var(--ink-2); }
.lp-footer-links a:hover { color: var(--ink); }
.lp-footer-legal {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  margin-top: 40px;
  padding-top: 20px;
  border-top: 1px solid var(--border);
  font-size: 12.5px;
  color: var(--ink-3);
}

/* ---------------- toast ---------------- */
.lp-toast {
  position: fixed;
  left: 50%;
  bottom: 28px;
  transform: translateX(-50%);
  background: var(--ink);
  color: #ffffff;
  font-size: 13px;
  padding: 10px 16px;
  border-radius: 10px;
  box-shadow: var(--shadow-hover);
  z-index: 60;
}
.lp-fade-enter-active, .lp-fade-leave-active { transition: opacity 0.16s ease; }
.lp-fade-enter-from, .lp-fade-leave-to { opacity: 0; }

/* ---------------- motion ---------------- */
@media (prefers-reduced-motion: no-preference) {
  .lp-hero-copy > * {
    animation: lp-rise 0.45s cubic-bezier(0.2, 0, 0, 1) both;
  }
  .lp-hero-copy > :nth-child(2) { animation-delay: 0.06s; }
  .lp-hero-copy > :nth-child(3) { animation-delay: 0.12s; }
  .lp-hero-copy > :nth-child(4) { animation-delay: 0.18s; }
  .lp-window { animation: lp-rise 0.5s cubic-bezier(0.2, 0, 0, 1) 0.2s both; }
}

@keyframes lp-rise {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

@media (prefers-reduced-motion: reduce) {
  .lp *,
  .lp *::before,
  .lp *::after {
    animation: none !important;
    transition: none !important;
  }
}

/* ---------------- responsive ---------------- */
@media (max-width: 1080px) {
  .lp-hero-copy { grid-column: 1 / span 12; }
  .lp-flow { grid-column: 1 / span 12; }
  .lp-span-7, .lp-span-5 { grid-column: span 12; }
  .lp-wide { grid-template-columns: minmax(0, 1fr); }
  .lp-split-head { grid-column: 1 / span 12; }
  .lp-steps, .lp-faq { grid-column: 1 / span 12; }
  .lp-cta { grid-template-columns: minmax(0, 1fr); }
  .lp-cta .lp-actions { justify-content: flex-start; }
}

@media (max-width: 820px) {
  .lp-navlinks { display: none; }
  .lp-hide-sm { display: none; }
  .lp-hero { padding-top: 40px; }
}

@media (max-width: 640px) {
  .lp { font-size: 15px; }
  .lp-hide-xs { display: none; }
  .lp-title { font-size: 40px; }
  .lp-sub { font-size: 16.5px; }
  .lp-actions { gap: 10px; }
  .lp-actions .lp-btn { width: 100%; }
  .lp-window { margin-top: 32px; }
  .lp-code { font-size: 10.5px; padding: 16px 14px; }
  .lp-tr {
    grid-template-columns: minmax(0, 1fr);
    gap: 4px;
    padding: 14px 16px;
    min-height: 0;
  }
  .lp-tr-head { display: none; }
  .lp-us {
    margin: 6px 0 0;
    padding: 4px 10px;
    border-radius: 8px;
    align-self: flex-start;
  }
  .lp-us::before {
    content: attr(data-label);
    margin-right: 6px;
    color: var(--accent);
    opacity: 0.75;
    font-size: 12px;
    font-weight: 400;
  }
  .lp-faq { padding: 4px 16px; }
  .lp-cta { padding: 24px; }
  .lp-footer-inner { flex-direction: column; gap: 24px; }
  .lp-footer-legal { flex-direction: column; gap: 6px; }
}
</style>
