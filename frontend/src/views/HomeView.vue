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

  <!-- Default Home Page — light landing -->
      <div v-else class="hub" data-testid="default-home">
    <a class="hub-skip" href="#main">{{ t('home.skipToContent') }}</a>

    <header class="hub-nav">
      <router-link to="/" class="hub-brand" :aria-label="siteName">
        <img class="hub-brand-mark" :src="siteLogo || '/logo.svg'" alt="" />
        <span class="hub-brand-name">{{ siteName }}</span>
      </router-link>

      <nav class="hub-navlinks" :aria-label="siteName">
        <a href="#features">{{ t('home.nav.features') }}</a>
        <a href="#integrate">{{ t('home.nav.integrate') }}</a>
        <a href="#compare">{{ t('home.nav.compare') }}</a>
        <a href="#faq">{{ t('home.nav.faq') }}</a>
      </nav>

      <div class="hub-navactions">
        <button type="button" class="hub-lang" @click="toggleLocale">{{ otherLocaleLabel }}</button>
        <router-link v-if="showModelPlazaEntry" class="hub-signin" to="/model-plaza">
          {{ t('nav.modelPlaza') }}
        </router-link>
        <router-link class="hub-signin" :to="isAuthenticated ? dashboardPath : '/login'">
          {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
        </router-link>
        <router-link v-if="!isAuthenticated" class="hub-btn hub-btn-sm" :to="ctaPath">
          {{ t('home.getStarted') }}
        </router-link>
      </div>
    </header>

    <main id="main">
      <!-- Field + board -->
      <section class="hub-hero">
        <div class="hub-hero-inner">
          <div class="hub-hero-copy">
            <h1 class="hub-display"><span>{{ t('home.heroLine1') }}</span><span>{{ t('home.heroLine2') }}</span></h1>
            <p class="hub-lede">{{ t('home.heroDescription') }}</p>
            <div class="hub-hero-actions">
              <router-link class="hub-btn hub-btn-invert" :to="ctaPath">
                {{ t('home.getStarted') }}
              </router-link>
              <a v-if="docUrl" class="hub-quiet-link" :href="docUrl" target="_blank" rel="noopener noreferrer">
                {{ t('home.docs') }}
              </a>
              <a v-else class="hub-quiet-link" href="#integrate">{{ t('home.nav.integrate') }}</a>
            </div>
          </div>

          <figure class="hub-board">
            <svg viewBox="0 0 460 300" role="img" :aria-label="t('home.features.unifiedGateway')">
              <g class="hub-board-lines" fill="none" stroke="currentColor" stroke-linecap="round">
                <path class="hub-wire" d="M96 150h56" />
                <rect x="152" y="118" width="92" height="64" rx="2" />
                <path class="hub-wire" d="M244 150h40" />
                <path class="hub-wire" d="M284 150c30 0 30-62 62-62h34" />
                <path class="hub-wire" d="M284 150h96" />
                <path class="hub-wire" d="M284 150c30 0 30 62 62 62h34" />
              </g>
              <g class="hub-board-nodes">
                <circle cx="284" cy="150" r="4" />
                <circle cx="380" cy="88" r="4" />
                <circle cx="380" cy="150" r="4" />
                <circle cx="380" cy="212" r="4" />
                <circle cx="96" cy="150" r="4" />
              </g>
              <g class="hub-board-labels">
                <text x="18" y="146">your key</text>
                <text x="18" y="164">sk-live</text>
                <text x="168" y="146">gateway</text>
                <text x="168" y="164">/v1</text>
                <text x="392" y="84">Anthropic</text>
                <text x="392" y="146">OpenAI</text>
                <text x="392" y="208">Gemini</text>
              </g>
            </svg>
          </figure>
        </div>
      </section>

      <!-- Specimen: overlaps the field -->
      <section class="hub-specimen">
        <div class="hub-specimen-panel">
          <div class="hub-specimen-bar">
            <div class="hub-tabs" role="tablist">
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
            <span class="hub-specimen-endpoint">{{ t('home.bench.status') }}</span>
          </div>

          <pre class="hub-code terminal-container"><code v-html="highlightedCode"></code></pre>

          <div class="hub-specimen-foot">
            <p class="hub-specimen-note">{{ t('home.bench.caption') }}</p>
            <button type="button" class="hub-copy" @click="copy(currentSnippet)">
              {{ t('home.steps.copy') }}
            </button>
          </div>
        </div>
      </section>

      <!-- Capabilities -->
      <section id="features" class="hub-features">
        <div class="hub-features-inner">
          <div class="hub-features-intro">
            <h2>{{ t('home.featuresTitle') }}</h2>
            <p>{{ t('home.featuresSubtitle') }}</p>
          </div>

          <ul class="hub-caps">
            <li>
              <h3>{{ t('home.features.unifiedGateway') }}</h3>
              <p>{{ t('home.features.unifiedGatewayDesc') }}</p>
            </li>
            <li>
              <h3>{{ t('home.features.multiAccount') }}</h3>
              <p>{{ t('home.features.multiAccountDesc') }}</p>
            </li>
            <li>
              <h3>{{ t('home.features.balanceQuota') }}</h3>
              <p>{{ t('home.features.balanceQuotaDesc') }}</p>
            </li>
          </ul>
        </div>
      </section>

      <!-- Integrate: a real sequence, so it is numbered -->
      <section id="integrate" class="hub-steps">
        <div class="hub-steps-inner">
          <div class="hub-steps-intro">
            <h2>{{ t('home.steps.title') }}</h2>
            <p>{{ t('home.steps.subtitle') }}</p>

            <div class="hub-endpoint">
              <span class="hub-endpoint-label">{{ t('home.steps.endpoint') }}</span>
              <code>{{ apiBase }}</code>
              <button type="button" class="hub-copy hub-copy-dark" @click="copy(apiBase)">
                {{ t('home.steps.copy') }}
              </button>
            </div>
            <p class="hub-endpoint-note">{{ t('home.steps.endpointNote') }}</p>
          </div>

          <ol class="hub-steps-list">
            <li>
              <h3>{{ t('home.steps.oneTitle') }}</h3>
              <p>{{ t('home.steps.oneDesc') }}</p>
            </li>
            <li>
              <h3>{{ t('home.steps.twoTitle') }}</h3>
              <p>{{ t('home.steps.twoDesc') }}</p>
            </li>
            <li>
              <h3>{{ t('home.steps.threeTitle') }}</h3>
              <p>{{ t('home.steps.threeDesc') }}</p>
            </li>
          </ol>
        </div>
      </section>

      <!-- Compare: second field -->
      <section id="compare" class="hub-compare">
        <div class="hub-compare-inner">
          <div class="hub-compare-intro">
            <h2>{{ t('home.comparison.title') }}</h2>
            <p>{{ t('home.comparison.subtitle') }}</p>
          </div>

          <div class="hub-table" role="table">
            <div class="hub-tr hub-tr-head" role="row">
              <span role="columnheader">{{ t('home.comparison.headers.feature') }}</span>
              <span role="columnheader">{{ t('home.comparison.headers.official') }}</span>
              <span role="columnheader" class="hub-us">{{ t('home.comparison.headers.us') }}</span>
            </div>
            <div class="hub-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.pricing.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.pricing.official') }}</span>
              <span role="cell" class="hub-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.pricing.us') }}</span>
            </div>
            <div class="hub-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.models.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.models.official') }}</span>
              <span role="cell" class="hub-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.models.us') }}</span>
            </div>
            <div class="hub-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.management.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.management.official') }}</span>
              <span role="cell" class="hub-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.management.us') }}</span>
            </div>
            <div class="hub-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.stability.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.stability.official') }}</span>
              <span role="cell" class="hub-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.stability.us') }}</span>
            </div>
            <div class="hub-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.control.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.control.official') }}</span>
              <span role="cell" class="hub-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.control.us') }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- FAQ -->
      <section id="faq" class="hub-faq">
        <div class="hub-faq-inner">
          <div class="hub-faq-intro">
            <h2>{{ t('home.faq.title') }}</h2>
            <p>{{ t('home.faq.subtitle') }}</p>
          </div>

          <div class="hub-faq-list">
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
      <section class="hub-close">
        <div class="hub-close-inner">
          <h2>{{ t('home.cta.title') }}</h2>
          <p>{{ t('home.cta.description') }}</p>
          <div class="hub-hero-actions">
            <router-link class="hub-btn hub-btn-invert" :to="isAuthenticated ? dashboardPath : ctaPath">
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.cta.button') }}
            </router-link>
            <router-link class="hub-quiet-link" :to="isAuthenticated ? dashboardPath : '/login'">
              {{ t('home.login') }}
            </router-link>
          </div>
        </div>
      </section>
    </main>

    <footer class="hub-footer">
      <div class="hub-footer-inner">
        <div class="hub-footer-brand">
          <router-link to="/" class="hub-brand hub-brand-footer">
            <img class="hub-brand-mark" :src="siteLogo || '/logo.svg'" alt="" />
            <span class="hub-brand-name">{{ siteName }}</span>
          </router-link>
          <p>{{ siteSubtitle }}</p>
        </div>

        <nav class="hub-footer-links" aria-label="Footer">
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
          <a href="#features">{{ t('home.nav.features') }}</a>
          <a href="#faq">{{ t('home.nav.faq') }}</a>
        </nav>
      </div>

      <div class="hub-footer-legal">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <p>sub2api · LGPL-3.0</p>
      </div>
    </footer>

    <transition name="hub-fade">
      <div v-if="toast" class="hub-toast" role="status">{{ toast }}</div>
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
const apiOrigin = env.VITE_PUBLIC_API_BASE || (typeof window !== 'undefined' ? window.location.origin : '')
const apiBase = `${apiOrigin}/v1`

const otherLocaleLabel = computed(() => (locale?.value === 'zh' ? 'EN' : '中文'))

async function toggleLocale() {
  const next = locale?.value === 'zh' ? 'en' : 'zh'
  await setLocale(next)
  window.location.reload()
}

const snippets: Record<'curl' | 'python', string> = {
  curl: `# Anthropic protocol
curl ${apiBase}/messages \\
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
    base_url="${apiOrigin}",
    api_key="sk-...",
)

msg = client.messages.create(
    model="claude-sonnet-4-5",
    max_tokens=512,
    messages=[{"role": "user", "content": "Hello"}],
)
print(msg.content[0].text)`,
}

const currentSnippet = computed(() => snippets[lang.value])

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
    const cls = match[1] ? 'hub-tok-com' : match[2] ? 'hub-tok-str' : match[3] ? 'hub-tok-kw' : 'hub-tok-num'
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
   Vexlune Hub — "The Bus"
   Electric-blue field, white panel, one switchboard.
   Flat colour only: no gradients, no shadows, no glass.
   ========================================================= */
.hub {
  --blue: #1b3bff;
  --blue-deep: #1229c4;
  --navy: #0a0f2c;
  --white: #ffffff;
  --tint: #eef0ff;
  --slate: #4a4f6b;
  --hair: #dfe3f4;
  --ice: #e6eaff;
  --key: #9db4ff;

  --shell: 1280px;
  --pad: clamp(20px, 5vw, 64px);
  --gap: clamp(40px, 6vw, 96px);

  position: relative;
  min-height: 100vh;
  background: var(--white);
  color: var(--navy);
  color-scheme: light;
  font-family: Helvetica, 'Helvetica Neue', Arial, 'PingFang SC', 'Microsoft YaHei', sans-serif;
  font-size: 17px;
  line-height: 1.55;
  -webkit-font-smoothing: antialiased;
  overflow-x: hidden;
}

.hub *,
.hub *::before,
.hub *::after { box-sizing: border-box; }
.hub :where(h1, h2, h3, p, figure) { margin: 0; }
.hub :where(ul, ol) { margin: 0; padding: 0; list-style: none; }
.hub a { color: inherit; text-decoration: none; }
.hub button { font: inherit; color: inherit; background: none; border: 0; cursor: pointer; }
.hub pre, .hub code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
.hub :focus-visible {
  outline: 3px solid var(--blue);
  outline-offset: 3px;
  border-radius: 1px;
}
.hub-hero :focus-visible,
.hub-close :focus-visible,
.hub-compare :focus-visible { outline-color: var(--white); }

.hub-skip {
  position: absolute;
  left: -9999px;
  top: 12px;
  padding: 10px 16px;
  background: var(--navy);
  color: var(--white);
  z-index: 90;
}
.hub-skip:focus { left: 12px; }

/* ---------------- nav ---------------- */
.hub-nav {
  display: flex;
  align-items: center;
  gap: clamp(20px, 3vw, 48px);
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
  padding-block: 22px;
}

.hub-brand { display: inline-flex; align-items: center; gap: 10px; }
.hub-brand-mark { width: 24px; height: 24px; object-fit: contain; display: block; }
.hub-brand-name { font-size: 1rem; font-weight: 700; letter-spacing: -0.015em; }

.hub-navlinks {
  display: flex;
  align-items: center;
  gap: clamp(16px, 2.2vw, 32px);
}
.hub-navlinks a {
  font-size: 0.95rem;
  color: var(--slate);
  padding-block: 6px;
}
.hub-navlinks a:hover { color: var(--blue); }

.hub-navactions {
  display: flex;
  align-items: center;
  gap: clamp(10px, 1.6vw, 22px);
  margin-left: auto;
}
.hub-lang {
  font-size: 0.82rem;
  color: var(--slate);
  padding: 6px 4px;
}
.hub-lang:hover { color: var(--blue); }
.hub-signin { font-size: 0.95rem; color: var(--navy); }
.hub-signin:hover { color: var(--blue); }

/* ---------------- buttons ---------------- */
.hub-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 52px;
  padding: 0 26px;
  background: var(--blue);
  color: var(--white);
  font-size: 1rem;
  font-weight: 600;
  border: 2px solid var(--blue);
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}
.hub-btn:hover { background: var(--blue-deep); border-color: var(--blue-deep); }
.hub a.hub-btn { color: var(--white); }
.hub a.hub-btn-invert { color: var(--blue); }
.hub a.hub-btn-invert:hover { color: var(--white); }
.hub-btn-sm { min-height: 40px; padding: 0 16px; font-size: 0.9rem; }

.hub-btn-invert {
  background: var(--white);
  color: var(--blue);
  border-color: var(--white);
}
.hub-btn-invert:hover {
  background: transparent;
  color: var(--white);
  border-color: var(--white);
}

.hub-quiet-link {
  display: inline-flex;
  align-items: center;
  min-height: 52px;
  color: var(--ice);
  font-size: 1rem;
  border-bottom: 2px solid transparent;
  padding-bottom: 2px;
}
.hub-quiet-link:hover { border-bottom-color: currentColor; }

/* ---------------- hero field ---------------- */
.hub-hero {
  background: var(--blue);
  color: var(--white);
  padding: clamp(56px, 7vw, 96px) 0 clamp(200px, 22vw, 280px);
}

.hub-hero-inner {
  display: grid;
  grid-template-columns: minmax(0, 6fr) minmax(0, 6fr);
  gap: var(--gap);
  align-items: center;
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
}

.hub-hero-copy { display: flex; flex-direction: column; gap: 28px; }

.hub-display span { display: block; }
.hub-display {
  font-size: clamp(2.6rem, 5.6vw, 5rem);
  line-height: 0.99;
  letter-spacing: -0.035em;
  font-weight: 700;
  max-width: 15ch;
}

.hub-lede {
  max-width: 46ch;
  color: var(--ice);
  font-size: clamp(1rem, 1.2vw, 1.15rem);
  line-height: 1.6;
}

.hub-hero-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 28px;
}

/* ---------------- switchboard ---------------- */
.hub-board {
  justify-self: end;
  width: min(100%, 620px);
  color: var(--white);
}
.hub-board svg { width: 100%; height: auto; display: block; overflow: visible; }
.hub-board-lines { stroke-width: 1.75; opacity: 0.95; }
.hub-board-lines rect { fill: none; }
.hub-board-nodes circle { fill: var(--white); }
.hub-board-labels text {
  fill: var(--ice);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 16px;
  letter-spacing: 0.01em;
}
.hub-wire { cursor: default; transition: stroke-width 0.15s ease; }
.hub-wire:hover { stroke-width: 3.5; }

/* ---------------- specimen panel ---------------- */
.hub-specimen {
  width: min(1120px, 100% - var(--pad) * 2);
  margin: -180px auto 0;
  position: relative;
  z-index: 2;
}
.hub-specimen-panel {
  background: var(--white);
  border: 2px solid var(--navy);
  border-radius: 2px;
}
.hub-specimen-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 16px;
  border-bottom: 2px solid var(--navy);
}
.hub-tabs { display: flex; gap: 6px; }
.hub-tabs button {
  min-height: 32px;
  padding: 0 12px;
  font-size: 0.88rem;
  font-weight: 600;
  color: var(--slate);
  border: 2px solid transparent;
}
.hub-tabs button:hover { color: var(--navy); }
.hub-tabs button.is-on {
  color: var(--white);
  background: var(--navy);
}
.hub-specimen-endpoint {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.78rem;
  color: var(--slate);
}

.hub-code {
  margin: 0;
  padding: 22px 20px;
  background: var(--navy);
  color: #dfe3f4;
  font-size: 13.5px;
  line-height: 1.7;
  overflow-x: auto;
  tab-size: 2;
}
.hub-code code { white-space: pre; }
.hub-tok-com { color: #7c84a8; }
.hub-tok-str { color: #9fe3b6; }
.hub-tok-kw { color: #9db4ff; }
.hub-tok-num { color: #ffd48a; }

.hub-specimen-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 16px;
}
.hub-specimen-note { color: var(--slate); font-size: 0.92rem; }
.hub-copy {
  min-height: 34px;
  padding: 0 12px;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--navy);
  border: 2px solid var(--navy);
  transition: background-color 0.15s ease, color 0.15s ease;
}
.hub-copy:hover { background: var(--navy); color: var(--white); }
.hub-copy-dark { border-color: var(--navy); }

/* ---------------- capabilities ---------------- */
.hub-features { padding: clamp(72px, 9vw, 128px) 0; }
.hub-features-inner {
  display: grid;
  grid-template-columns: minmax(0, 5fr) minmax(0, 6fr);
  gap: var(--gap);
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
  align-items: start;
}
.hub-features-intro h2 {
  font-size: clamp(1.9rem, 3.2vw, 3rem);
  line-height: 1.06;
  letter-spacing: -0.03em;
  font-weight: 700;
}
.hub-features-intro p {
  margin-top: 18px;
  max-width: 34ch;
  color: var(--slate);
}

.hub-features-intro h2, .hub-steps-intro h2, .hub-compare-intro h2, .hub-faq-intro h2 { text-wrap: balance; }

.hub-caps { display: grid; gap: clamp(28px, 3.4vw, 44px); }
.hub-caps h3 {
  font-size: 1.28rem;
  font-weight: 700;
  letter-spacing: -0.015em;
}
.hub-caps p {
  margin-top: 8px;
  max-width: 52ch;
  color: var(--slate);
}

/* ---------------- steps ---------------- */
.hub-steps {
  background: var(--tint);
  padding: clamp(72px, 9vw, 128px) 0;
}
.hub-steps-inner {
  display: grid;
  grid-template-columns: minmax(0, 5fr) minmax(0, 6fr);
  gap: var(--gap);
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
  align-items: start;
}
.hub-steps-intro h2 {
  font-size: clamp(1.9rem, 3.2vw, 3rem);
  line-height: 1.06;
  letter-spacing: -0.03em;
  font-weight: 700;
}
.hub-steps-intro > p {
  margin-top: 16px;
  max-width: 34ch;
  color: var(--slate);
}

.hub-endpoint {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 32px;
  padding: 12px 14px;
  background: var(--white);
  border: 2px solid var(--navy);
  border-radius: 2px;
  flex-wrap: wrap;
}
.hub-endpoint-label {
  font-size: 0.82rem;
  color: var(--slate);
}
.hub-endpoint code {
  font-size: 0.92rem;
  font-weight: 600;
  color: var(--navy);
  margin-right: auto;
  overflow: hidden;
  text-overflow: ellipsis;
}
.hub-endpoint-note { margin-top: 12px; font-size: 0.9rem; color: var(--slate); max-width: 40ch; }

.hub-steps-list {
  counter-reset: hubstep;
  display: grid;
  gap: clamp(24px, 3vw, 36px);
}
.hub-steps-list li {
  counter-increment: hubstep;
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr);
  gap: 8px 18px;
}
.hub-steps-list li::before {
  content: counter(hubstep);
  grid-row: span 2;
  font-size: 2.6rem;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.04em;
  color: var(--blue);
  font-variant-numeric: tabular-nums;
}
.hub-steps-list h3 { font-size: 1.16rem; font-weight: 700; letter-spacing: -0.012em; }
.hub-steps-list p { color: var(--slate); max-width: 48ch; }

/* ---------------- compare field ---------------- */
.hub-compare {
  background: var(--navy);
  color: var(--white);
  padding: clamp(72px, 9vw, 128px) 0;
}
.hub-compare-inner {
  display: grid;
  grid-template-columns: minmax(0, 4fr) minmax(0, 8fr);
  gap: var(--gap);
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
  align-items: start;
}
.hub-compare-intro h2 {
  font-size: clamp(1.9rem, 3.2vw, 3rem);
  line-height: 1.06;
  letter-spacing: -0.03em;
  font-weight: 700;
}
.hub-compare-intro p {
  margin-top: 16px;
  color: rgba(255, 255, 255, 0.72);
  max-width: 32ch;
}

.hub-table { display: grid; }
.hub-tr {
  display: grid;
  grid-template-columns: minmax(110px, 1fr) minmax(110px, 1fr) minmax(130px, 1.15fr);
  gap: 16px;
  padding: 16px 14px;
  font-size: 0.95rem;
  color: rgba(255, 255, 255, 0.72);
  border-top: 1px solid rgba(255, 255, 255, 0.16);
}
.hub-tr:last-child { border-bottom: 1px solid rgba(255, 255, 255, 0.16); }
.hub-tr-head {
  border-top: 0;
  font-size: 0.84rem;
  color: rgba(255, 255, 255, 0.55);
}
.hub-tr > span:first-child { color: rgba(255, 255, 255, 0.92); }
.hub-us {
  color: var(--white);
  font-weight: 600;
  background: rgba(27, 59, 255, 0.22);
  padding-inline: 14px;
  margin-inline: -14px;
}
.hub-tr-head .hub-us { font-weight: 600; color: var(--white); }

/* ---------------- faq ---------------- */
.hub-faq { padding: clamp(72px, 9vw, 128px) 0; }
.hub-faq-inner {
  display: grid;
  grid-template-columns: minmax(0, 4fr) minmax(0, 7fr);
  gap: var(--gap);
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
  align-items: start;
}
.hub-faq-intro h2 {
  font-size: clamp(1.9rem, 3.2vw, 3rem);
  line-height: 1.06;
  letter-spacing: -0.03em;
  font-weight: 700;
}
.hub-faq-intro p { margin-top: 16px; color: var(--slate); max-width: 30ch; }

.hub-faq-list { border-top: 1px solid var(--hair); }
.hub-faq details { border-bottom: 1px solid var(--hair); }
.hub-faq summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 22px 2px;
  cursor: pointer;
  font-size: 1.05rem;
  font-weight: 600;
  list-style: none;
}
.hub-faq summary::-webkit-details-marker { display: none; }
.hub-faq summary span {
  position: relative;
  width: 14px;
  height: 14px;
  flex: none;
}
.hub-faq summary span::before,
.hub-faq summary span::after {
  content: "";
  position: absolute;
  left: 0;
  top: 6px;
  width: 14px;
  height: 2px;
  background: var(--blue);
  transition: transform 0.16s ease;
}
.hub-faq summary span::after { transform: rotate(90deg); }
.hub-faq details[open] summary span::after { transform: rotate(0deg); }
.hub-faq details p {
  padding: 0 2px 24px;
  max-width: 68ch;
  color: var(--slate);
}

/* ---------------- close ---------------- */
.hub-close {
  background: var(--blue);
  color: var(--white);
  padding: clamp(64px, 8vw, 112px) 0;
}
.hub-close-inner {
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
  align-items: flex-start;
}
.hub-close h2 {
  font-size: clamp(2rem, 4.2vw, 3.6rem);
  line-height: 1.02;
  letter-spacing: -0.035em;
  font-weight: 700;
  max-width: 18ch;
}
.hub-close p { color: var(--ice); max-width: 46ch; }

/* ---------------- footer ---------------- */
.hub-footer {
  background: var(--navy);
  color: var(--white);
  padding: clamp(40px, 5vw, 64px) 0 28px;
}
.hub-footer-inner {
  display: flex;
  justify-content: space-between;
  gap: 40px;
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin-inline: auto;
}
.hub-brand-footer { color: var(--white); }
.hub-footer-brand p { margin-top: 12px; color: rgba(255, 255, 255, 0.62); max-width: 32ch; font-size: 0.95rem; }
.hub-footer-links { display: flex; flex-wrap: wrap; gap: 26px; align-items: flex-start; }
.hub-footer-links a { color: rgba(255, 255, 255, 0.82); font-size: 0.95rem; }
.hub-footer-links a:hover { color: var(--white); }
.hub-footer-legal {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  width: min(var(--shell), 100% - var(--pad) * 2);
  margin: 40px auto 0;
  padding-top: 20px;
  border-top: 1px solid rgba(255, 255, 255, 0.14);
  font-size: 0.8rem;
  color: rgba(255, 255, 255, 0.55);
}

/* ---------------- toast ---------------- */
.hub-toast {
  position: fixed;
  left: 50%;
  bottom: 28px;
  transform: translateX(-50%);
  background: var(--navy);
  color: var(--white);
  font-size: 0.88rem;
  padding: 10px 18px;
  z-index: 70;
}
.hub-fade-enter-active, .hub-fade-leave-active { transition: opacity 0.16s ease; }
.hub-fade-enter-from, .hub-fade-leave-to { opacity: 0; }

/* ---------------- one page-load moment ---------------- */
@media (prefers-reduced-motion: no-preference) {
  .hub-hero-copy > * {
    animation: hub-in 0.62s cubic-bezier(0.22, 0.61, 0.36, 1) both;
  }
  .hub-hero-copy > :nth-child(2) { animation-delay: 0.08s; }
  .hub-hero-copy > :nth-child(3) { animation-delay: 0.16s; }

  .hub-wire {
    stroke-dasharray: 260;
    stroke-dashoffset: 260;
    animation: hub-draw 0.9s cubic-bezier(0.3, 0.7, 0.3, 1) 0.15s forwards;
  }
  .hub-wire:nth-of-type(2) { animation-delay: 0.3s; }
  .hub-wire:nth-of-type(3) { animation-delay: 0.4s; }
  .hub-wire:nth-of-type(4) { animation-delay: 0.5s; }
  .hub-wire:nth-of-type(5) { animation-delay: 0.6s; }
}

@keyframes hub-in {
  from { opacity: 0; transform: translateY(14px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes hub-draw {
  to { stroke-dashoffset: 0; }
}

@media (prefers-reduced-motion: reduce) {
  .hub *,
  .hub *::before,
  .hub *::after {
    animation: none !important;
    transition: none !important;
  }
  .hub-wire { stroke-dasharray: none; stroke-dashoffset: 0; }
}

/* ---------------- responsive ---------------- */
@media (max-width: 1080px) {
  .hub-hero-inner,
  .hub-features-inner,
  .hub-steps-inner,
  .hub-compare-inner,
  .hub-faq-inner { grid-template-columns: minmax(0, 1fr); }
  .hub-board { justify-self: start; }
  .hub-specimen { margin-top: -96px; }
}

@media (max-width: 820px) {
  .hub-navlinks a,
  .hub-lang,
  .hub-signin {
    display: inline-flex;
    align-items: center;
    min-height: 44px;
    padding-inline: 8px;
  }
  .hub-navlinks { display: none; }
  .hub-specimen { margin-top: -72px; }
  .hub-specimen-foot { flex-direction: column; align-items: flex-start; }
}

@media (max-width: 640px) {
  .hub { font-size: 16px; }
  .hub-nav { padding-block: 16px; gap: 12px; }
  .hub-signin { display: none; }
  .hub-hero { padding-bottom: 140px; }
  .hub-hero-actions { gap: 16px; }
  .hub-hero-actions .hub-btn { width: 100%; }
  .hub-display { font-size: clamp(2.15rem, 9.4vw, 2.9rem); }
  .hub-features-intro h2, .hub-steps-intro h2, .hub-compare-intro h2, .hub-faq-intro h2 { font-size: clamp(1.6rem, 7.4vw, 2rem); }
  .hub-board svg text { font-size: 17px; }
  .hub-specimen { width: calc(100% - var(--pad) * 2); margin-top: -64px; }
  .hub-code { font-size: 10.5px; padding: 16px 14px; }
  .hub-copy, .hub-tabs button, .hub-btn-sm { min-height: 44px; }
  .hub-steps-list li { grid-template-columns: 48px minmax(0, 1fr); }
  .hub-steps-list li::before { font-size: 2rem; }
  .hub-tr {
    grid-template-columns: minmax(0, 1fr);
    gap: 6px;
    padding: 16px 2px;
  }
  .hub-tr-head { display: none; }
  .hub-us {
    margin-inline: 0;
    padding-inline: 10px;
    border-left: 3px solid var(--blue);
  }
  .hub-us::before {
    content: attr(data-label);
    display: block;
    font-size: 0.78rem;
    font-weight: 400;
    color: rgba(255, 255, 255, 0.6);
    margin-bottom: 2px;
  }
  .hub-footer-inner { flex-direction: column; }
  .hub-footer-legal { flex-direction: column; gap: 6px; }
}
</style>
