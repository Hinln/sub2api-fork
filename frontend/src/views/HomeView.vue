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
    <div v-else class="vxl" data-testid="default-home">
    <a class="vxl-skip" href="#main">{{ t('home.skipToContent') }}</a>

    <header class="vxl-nav" :class="{ 'is-stuck': scrolled }">
      <div class="vxl-rail vxl-nav-inner">
        <router-link to="/" class="vxl-brand" :aria-label="siteName">
          <span class="vxl-brand-mark"><img :src="siteLogo || '/logo.svg'" alt="" /></span>
          <span class="vxl-brand-name">{{ siteName }}</span>
        </router-link>

        <nav class="vxl-links" :aria-label="siteName">
          <a href="#features">{{ t('home.nav.features') }}</a>
          <a href="#integrate">{{ t('home.nav.integrate') }}</a>
          <a href="#compare">{{ t('home.nav.compare') }}</a>
          <a href="#models">{{ t('home.nav.models') }}</a>
          <a href="#faq">{{ t('home.nav.faq') }}</a>
        </nav>

        <div class="vxl-actions">
          <button type="button" class="vxl-lang" @click="toggleLocale">{{ otherLocaleLabel }}</button>
          <router-link v-if="showModelPlazaEntry" to="/model-plaza" class="vxl-ghost vxl-hide-sm">
            {{ t('nav.modelPlaza') }}
          </router-link>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="vxl-ghost vxl-hide-sm">
            {{ t('home.docs') }}
          </a>
          <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="vxl-ghost vxl-hide-xs">
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
          <router-link v-if="!isAuthenticated" :to="ctaPath" class="vxl-btn vxl-btn-sm">
            {{ t('home.getStarted') }}
          </router-link>
        </div>
      </div>
    </header>

    <main id="main">
      <!-- Hero: one screen, asymmetric, no ground effects -->
      <section class="vxl-hero">
        <div class="vxl-rail vxl-hero-grid">
          <div class="vxl-hero-copy">
            <p class="vxl-kicker">
              <span class="vxl-kicker-rule" aria-hidden="true"></span>
              {{ t('home.badge') }}
            </p>

            <h1 class="vxl-display">
              {{ t('home.heroLine1') }}<br />
              <em>{{ t('home.heroLine2') }}</em>
            </h1>

            <p class="vxl-lead">{{ t('home.heroDescription') }}</p>

            <div class="vxl-hero-actions">
              <router-link :to="ctaPath" class="vxl-btn">
                {{ t('home.getStarted') }}
                <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h9M8.5 4l4 4-4 4" /></svg>
              </router-link>
              <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="vxl-arrow-link">
                {{ t('home.docs') }}
              </a>
              <a v-else href="#integrate" class="vxl-arrow-link">{{ t('home.nav.integrate') }}</a>
            </div>

          </div>

          <div class="vxl-hero-panel">
            <div class="vxl-bench terminal-container">
              <div class="vxl-bench-bar">
                <div class="vxl-tabs" role="tablist">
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
                <span class="vxl-bench-route">{{ t('home.bench.status') }}</span>
              </div>

              <pre class="vxl-code"><code v-html="highlightedCode"></code></pre>

              <div class="vxl-bench-foot">
                <span class="vxl-mono">POST /v1/messages</span>
                <button type="button" class="vxl-copy" @click="copy(currentSnippet)">
                  {{ t('home.steps.copy') }}
                </button>
              </div>
            </div>
            <p class="vxl-panel-note">{{ t('home.bench.caption') }}</p>
          </div>
        </div>

        <div class="vxl-rail vxl-facts-row">
          <ul class="vxl-facts" :aria-label="t('home.featuresSubtitle')">
            <li>{{ t('home.tags.subscriptionToApi') }}</li>
            <li>{{ t('home.tags.stickySession') }}</li>
            <li>{{ t('home.tags.realtimeBilling') }}</li>
          </ul>
        </div>
      </section>

      <!-- Compatibility band: a rule-bounded roster, not cards -->
      <div class="vxl-band">
        <div class="vxl-rail vxl-compat">
          <p class="vxl-mono vxl-compat-label">{{ t('home.compat.label') }}</p>
          <ul class="vxl-clients" aria-label="Compatible clients">
            <li>Claude Code</li>
            <li>Cursor</li>
            <li>Cline</li>
            <li>Cherry Studio</li>
            <li>OpenAI SDK</li>
            <li>Anthropic SDK</li>
          </ul>
        </div>
      </div>

      <!-- Features: capability ledger, asymmetric -->
      <section id="features" class="vxl-section">
        <div class="vxl-rail vxl-split">
          <header class="vxl-split-head">
            <p class="vxl-kicker">Capabilities</p>
            <h2>{{ t('home.featuresTitle') }}</h2>
            <p class="vxl-note">{{ t('home.featuresSubtitle') }}</p>
          </header>

          <div class="vxl-ledger">
            <article class="vxl-row">
              <p class="vxl-tag">Gateway</p>
              <div class="vxl-row-body">
                <h3>{{ t('home.features.unifiedGateway') }}</h3>
                <p>{{ t('home.features.unifiedGatewayDesc') }}</p>
              </div>
            </article>

            <article class="vxl-row">
              <p class="vxl-tag">Pool</p>
              <div class="vxl-row-body">
                <h3>{{ t('home.features.multiAccount') }}</h3>
                <p>{{ t('home.features.multiAccountDesc') }}</p>
              </div>
            </article>

            <article class="vxl-row">
              <p class="vxl-tag">Billing</p>
              <div class="vxl-row-body">
                <h3>{{ t('home.features.balanceQuota') }}</h3>
                <p>{{ t('home.features.balanceQuotaDesc') }}</p>
              </div>
            </article>

            <!-- One diagram: one key, one gateway, three lanes -->
            <figure class="vxl-diagram">
              <svg class="vxl-diagram-landscape" viewBox="0 0 640 148" role="img" aria-label="One key through one gateway to three provider lanes">
                <g fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round">
                  <rect x="1" y="56" width="104" height="36" rx="4" />
                  <path d="M105 74h62" />
                  <path d="M167 74h18" />
                  <rect x="185" y="48" width="150" height="52" rx="4" />
                  <path d="M335 74h72" />
                  <path d="M407 74c26 0 26-40 52-40h60" />
                  <path d="M407 74h112" />
                  <path d="M407 74c26 0 26 40 52 40h60" />
                  <circle cx="379" cy="74" r="2.5" fill="currentColor" stroke="none" />
                  <circle cx="519" cy="34" r="2.5" fill="currentColor" stroke="none" />
                  <circle cx="519" cy="74" r="2.5" fill="currentColor" stroke="none" />
                  <circle cx="519" cy="114" r="2.5" fill="currentColor" stroke="none" />
                </g>
                <g class="vxl-diagram-text">
                  <text x="18" y="78">sk-…</text>
                  <text x="203" y="78">/v1/messages</text>
                  <text x="536" y="38">anthropic</text>
                  <text x="536" y="78">openai</text>
                  <text x="536" y="118">gemini</text>
                </g>
              </svg>

              <svg class="vxl-diagram-portrait" viewBox="0 0 340 268" role="img" aria-label="One key through one gateway to three provider lanes">
                <g fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round">
                  <rect x="96" y="4" width="148" height="34" rx="4" />
                  <path d="M170 38v18" />
                  <rect x="58" y="56" width="224" height="40" rx="4" />
                  <path d="M170 96v20" />
                  <path d="M170 116H40v22" />
                  <path d="M170 116v22" />
                  <path d="M170 116h130v22" />
                  <circle cx="40" cy="148" r="2.5" fill="currentColor" stroke="none" />
                  <circle cx="170" cy="148" r="2.5" fill="currentColor" stroke="none" />
                  <circle cx="300" cy="148" r="2.5" fill="currentColor" stroke="none" />
                  <rect x="4" y="164" width="72" height="30" rx="4" />
                  <rect x="134" y="164" width="72" height="30" rx="4" />
                  <rect x="264" y="164" width="72" height="30" rx="4" />
                </g>
                <g class="vxl-diagram-text">
                  <text x="118" y="26">sk-…</text>
                  <text x="82" y="81">/v1/messages</text>
                  <text x="14" y="184">anthropic</text>
                  <text x="148" y="184">openai</text>
                  <text x="278" y="184">gemini</text>
                </g>
              </svg>
            </figure>

            <div class="vxl-proto">
              <p class="vxl-note">{{ t('home.compat.note') }}</p>
              <ul>
                <li><code><b>POST</b> /v1/messages</code></li>
                <li><code><b>POST</b> /v1/chat/completions</code></li>
                <li><code><b>POST</b> /v1/responses</code></li>
              </ul>
            </div>
          </div>
        </div>
      </section>

      <!-- Integrate: endpoint + three labelled moves -->
      <section id="integrate" class="vxl-section vxl-section-alt">
        <div class="vxl-rail vxl-split">
          <header class="vxl-split-head">
            <p class="vxl-kicker">Quick start</p>
            <h2>{{ t('home.steps.title') }}</h2>
            <p class="vxl-note">{{ t('home.steps.subtitle') }}</p>
          </header>

          <div class="vxl-endpoint">
            <p class="vxl-mono">{{ t('home.steps.endpoint') }} · BASE_URL</p>
            <div class="vxl-endpoint-box">
              <code>{{ apiBase }}</code>
              <button type="button" class="vxl-copy" @click="copy(apiBase)">{{ t('home.steps.copy') }}</button>
            </div>
            <p class="vxl-note">{{ t('home.steps.endpointNote') }}</p>
          </div>
        </div>

        <div class="vxl-rail vxl-steps">
          <article class="vxl-step">
            <p class="vxl-tag">Endpoint</p>
            <h3>{{ t('home.steps.oneTitle') }}</h3>
            <p>{{ t('home.steps.oneDesc') }}</p>
          </article>
          <article class="vxl-step">
            <p class="vxl-tag">Key</p>
            <h3>{{ t('home.steps.twoTitle') }}</h3>
            <p>{{ t('home.steps.twoDesc') }}</p>
          </article>
          <article class="vxl-step">
            <p class="vxl-tag">Request</p>
            <h3>{{ t('home.steps.threeTitle') }}</h3>
            <p>{{ t('home.steps.threeDesc') }}</p>
          </article>
        </div>
      </section>

      <!-- Compare: spec sheet -->
      <section id="compare" class="vxl-section">
        <div class="vxl-rail vxl-split">
          <header class="vxl-split-head">
            <p class="vxl-kicker">Compare</p>
            <h2>{{ t('home.comparison.title') }}</h2>
            <p class="vxl-note">{{ t('home.comparison.subtitle') }}</p>
          </header>

          <div class="vxl-table" role="table">
            <div class="vxl-tr vxl-tr-head" role="row">
              <span role="columnheader">{{ t('home.comparison.headers.feature') }}</span>
              <span role="columnheader">{{ t('home.comparison.headers.official') }}</span>
              <span role="columnheader" class="vxl-tr-us">{{ t('home.comparison.headers.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.pricing.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.pricing.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.pricing.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.models.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.models.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.models.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.management.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.management.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.management.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.stability.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.stability.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.stability.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.control.feature') }}</span>
              <span role="cell">{{ t('home.comparison.items.control.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.control.us') }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- Models: roster -->
      <section id="models" class="vxl-section vxl-section-alt vxl-section-tight">
        <div class="vxl-rail vxl-split">
          <header class="vxl-split-head">
            <p class="vxl-kicker">Providers</p>
            <h2>{{ t('home.providers.title') }}</h2>
            <p class="vxl-note">{{ t('home.providers.description') }}</p>
          </header>

          <ul class="vxl-roster">
            <li>
              <span class="vxl-provider-mark" style="--c: #d97757" aria-hidden="true">C</span>
              <span class="vxl-provider-name">Claude</span>
              <span class="vxl-provider-state">{{ t('home.providers.supported') }}</span>
            </li>
            <li>
              <span class="vxl-provider-mark" style="--c: #10a37f" aria-hidden="true">G</span>
              <span class="vxl-provider-name">GPT</span>
              <span class="vxl-provider-state">{{ t('home.providers.supported') }}</span>
            </li>
            <li>
              <span class="vxl-provider-mark" style="--c: #4285f4" aria-hidden="true">G</span>
              <span class="vxl-provider-name">Gemini</span>
              <span class="vxl-provider-state">{{ t('home.providers.supported') }}</span>
            </li>
            <li>
              <span class="vxl-provider-mark" style="--c: #6b7280" aria-hidden="true">A</span>
              <span class="vxl-provider-name">Antigravity</span>
              <span class="vxl-provider-state">{{ t('home.providers.supported') }}</span>
            </li>
            <li class="is-muted">
              <span class="vxl-provider-mark" style="--c: #9ca3af" aria-hidden="true">+</span>
              <span class="vxl-provider-name">{{ t('home.providers.more') }}</span>
              <span class="vxl-provider-state">{{ t('home.providers.soon') }}</span>
            </li>
          </ul>
        </div>
      </section>

      <!-- FAQ -->
      <section id="faq" class="vxl-section">
        <div class="vxl-rail vxl-split">
          <header class="vxl-split-head">
            <p class="vxl-kicker">FAQ</p>
            <h2>{{ t('home.faq.title') }}</h2>
            <p class="vxl-note">{{ t('home.faq.subtitle') }}</p>
          </header>

          <div class="vxl-faq">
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

      <!-- CTA -->
      <section class="vxl-cta-section">
        <div class="vxl-rail vxl-cta">
          <div>
            <p class="vxl-kicker">Start</p>
            <h2 class="vxl-cta-title">{{ t('home.cta.title') }}</h2>
            <p class="vxl-note">{{ t('home.cta.description') }}</p>
          </div>
          <div class="vxl-cta-actions">
            <router-link :to="isAuthenticated ? dashboardPath : ctaPath" class="vxl-btn">
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.cta.button') }}
              <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h9M8.5 4l4 4-4 4" /></svg>
            </router-link>
            <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="vxl-arrow-link">
              {{ t('home.login') }}
            </router-link>
          </div>
        </div>
      </section>
    </main>

    <footer class="vxl-footer">
      <div class="vxl-rail vxl-footer-main">
        <div class="vxl-footer-brand">
          <router-link to="/" class="vxl-brand">
            <span class="vxl-brand-mark"><img :src="siteLogo || '/logo.svg'" alt="" /></span>
            <span class="vxl-brand-name">{{ siteName }}</span>
          </router-link>
          <p class="vxl-note">{{ siteSubtitle }}</p>
        </div>

        <nav class="vxl-footer-links" aria-label="Footer">
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
          <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
          <a href="#features">{{ t('home.nav.features') }}</a>
          <a href="#faq">{{ t('home.nav.faq') }}</a>
        </nav>
      </div>

      <div class="vxl-rail vxl-footer-bottom">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <p class="vxl-mono">sub2api · LGPL-3.0</p>
      </div>
    </footer>

    <transition name="vxl-fade">
      <div v-if="toast" class="vxl-toast" role="status">{{ toast }}</div>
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
    const cls = match[1] ? 'vxl-tok-com' : match[2] ? 'vxl-tok-str' : match[3] ? 'vxl-tok-kw' : 'vxl-tok-num'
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
   Vexlune Hub — spec-sheet landing
   Paper + ink + one cobalt accent. No gradients, no shadows,
   no glass, no decorative numbering.
   ========================================================= */
.vxl {
  --paper: #f8f7f3;
  --surface: #ffffff;
  --ink: #141815;
  --body: #3d453e;
  --muted: #6a736c;
  --rule: #d7dad2;
  --rule-soft: #e7e9e2;
  --accent: #1e3fd6;
  --accent-soft: #e8ecfb;
  --code-bg: #141816;
  --code-ink: #cfd6cd;
  --code-dim: #6f7d72;
  --code-str: #b9d39a;
  --code-kw: #8fb6ff;
  --code-num: #e0b87a;

  --rail: 1200px;
  --gutter: clamp(20px, 4vw, 56px);
  --nav-h: 68px;

  --serif: 'Iowan Old Style', 'Palatino Linotype', 'Book Antiqua', Palatino, Georgia, 'Songti SC', 'Noto Serif CJK SC', serif;
  --sans: Inter, -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif;
  --mono: ui-monospace, SFMono-Regular, 'SF Mono', Menlo, Consolas, 'Liberation Mono', monospace;

  position: relative;
  min-height: 100vh;
  background: var(--paper);
  color: var(--ink);
  color-scheme: light;
  font-family: var(--sans);
  font-size: 15.5px;
  line-height: 1.65;
  -webkit-font-smoothing: antialiased;
  overflow-x: hidden;
}

.vxl *,
.vxl *::before,
.vxl *::after { box-sizing: border-box; }
.vxl :where(h1, h2, h3, p, figure, dl, dd) { margin: 0; }
.vxl :where(ul, ol) { margin: 0; padding: 0; list-style: none; }
.vxl a { color: inherit; text-decoration: none; }
.vxl button { font: inherit; color: inherit; background: none; border: 0; cursor: pointer; }
.vxl code, .vxl pre, .vxl .vxl-mono { font-family: var(--mono); }
.vxl :focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; border-radius: 2px; }
.vxl ::selection { background: var(--accent-soft); }

.vxl-rail {
  width: min(var(--rail), calc(100% - var(--gutter) * 2));
  margin-inline: auto;
}

.vxl-skip {
  position: absolute;
  left: -9999px;
  top: 0;
  padding: 10px 14px;
  background: var(--ink);
  color: var(--paper);
  font-size: 13px;
  z-index: 100;
}
.vxl-skip:focus { left: 12px; top: 12px; }

/* ---------- shared type ---------- */
.vxl-kicker {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--muted);
}
.vxl-kicker-rule { width: 26px; height: 1px; background: var(--rule); }

.vxl-display {
  font-family: var(--serif);
  font-weight: 400;
  font-size: clamp(2.5rem, 5.1vw, 4.5rem);
  line-height: 1.03;
  letter-spacing: -0.028em;
}
.vxl-display em {
  font-style: italic;
  color: var(--ink);
}

.vxl-lead {
  max-width: 46ch;
  color: var(--body);
  font-size: clamp(1rem, 1.15vw, 1.12rem);
  line-height: 1.6;
}

.vxl-note {
  color: var(--muted);
  font-size: 0.92rem;
  line-height: 1.65;
  max-width: 52ch;
}

.vxl-mono {
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--muted);
}

.vxl-tag {
  font-family: var(--mono);
  font-size: 10.5px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--muted);
  padding-top: 4px;
}

/* ---------- buttons and links ---------- */
.vxl-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  height: 44px;
  padding: 0 20px;
  border: 1px solid var(--ink);
  background: var(--ink);
  color: var(--paper);
  font-size: 0.9rem;
  font-weight: 500;
  white-space: nowrap;
  transition: transform 0.14s ease, background-color 0.14s ease;
}
.vxl-btn svg { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.6; }
.vxl a.vxl-btn { color: var(--paper); }
.vxl-btn:hover { background: #000; transform: translateY(-1px); }
.vxl-btn:active { transform: translateY(0); }
.vxl-btn-sm { height: 36px; padding: 0 14px; font-size: 0.84rem; }

.vxl-ghost {
  display: inline-flex;
  align-items: center;
  height: 36px;
  padding: 0 6px;
  color: var(--body);
  font-size: 0.86rem;
  border-bottom: 1px solid transparent;
}
.vxl-ghost:hover { color: var(--ink); border-bottom-color: var(--ink); }

.vxl-arrow-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 44px;
  color: var(--ink);
  font-size: 0.9rem;
  border-bottom: 1px solid var(--rule);
  transition: border-color 0.14s ease;
}
.vxl-arrow-link::after {
  content: "→";
  font-family: var(--mono);
  transition: transform 0.14s ease;
}
.vxl-arrow-link:hover { border-bottom-color: var(--ink); }
.vxl-arrow-link:hover::after { transform: translateX(3px); }

/* ---------- nav ---------- */
.vxl-nav {
  position: sticky;
  top: 0;
  z-index: 40;
  background: var(--paper);
  border-bottom: 1px solid transparent;
  transition: border-color 0.16s ease;
}
.vxl-nav.is-stuck { border-bottom-color: var(--rule); }

.vxl-nav-inner {
  display: flex;
  align-items: center;
  gap: 28px;
  height: var(--nav-h);
}

.vxl-brand { display: inline-flex; align-items: center; gap: 10px; }
.vxl-brand-mark {
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border: 1px solid var(--rule);
  background: var(--surface);
}
.vxl-brand-mark img { width: 18px; height: 18px; object-fit: contain; display: block; }
.vxl-brand-name { font-size: 0.98rem; font-weight: 600; letter-spacing: -0.01em; }

.vxl-links {
  display: flex;
  align-items: center;
  gap: 22px;
  margin-left: 12px;
}
.vxl-links a {
  font-size: 0.86rem;
  color: var(--body);
  padding: 4px 0;
  border-bottom: 1px solid transparent;
}
.vxl-links a:hover { color: var(--ink); border-bottom-color: var(--rule); }

.vxl-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-left: auto;
}
.vxl-lang {
  height: 30px;
  padding: 0 8px;
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.08em;
  color: var(--muted);
  border: 1px solid transparent;
}
.vxl-lang:hover { color: var(--ink); border-color: var(--rule); }

/* ---------- hero ---------- */
.vxl-hero {
  min-height: calc(100svh - var(--nav-h));
  display: flex;
  flex-direction: column;
  padding: 0;
}

.vxl-hero-grid {
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 7fr) minmax(0, 4.6fr);
  gap: clamp(32px, 5vw, 80px);
  align-items: center;
  padding-block: clamp(24px, 4vh, 48px);
}

.vxl-hero-copy { display: flex; flex-direction: column; gap: 26px; }
.vxl-hero-copy .vxl-display { margin-top: -6px; }

.vxl-hero-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 22px;
}

.vxl-facts-row {
  border-top: 1px solid var(--rule);
  padding: 14px 0 clamp(16px, 2.4vh, 26px);
}
.vxl-facts {
  display: flex;
  flex-wrap: wrap;
  gap: 0;
}
.vxl-facts li {
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--muted);
  padding: 0 18px;
  border-left: 1px solid var(--rule);
}
.vxl-facts li:first-child { padding-left: 0; border-left: 0; }

.vxl-hero-panel { display: flex; flex-direction: column; gap: 12px; }

/* code bench: the product itself, flat */
.vxl-bench {
  border: 1px solid var(--rule);
  background: var(--code-bg);
  color: var(--code-ink);
}
.vxl-bench-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 0 12px;
  height: 42px;
  border-bottom: 1px solid #242a26;
}
.vxl-tabs { display: flex; gap: 2px; }
.vxl-tabs button {
  height: 28px;
  padding: 0 10px;
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.08em;
  color: #7f8c82;
  border-bottom: 1px solid transparent;
}
.vxl-tabs button:hover { color: var(--code-ink); }
.vxl-tabs button.is-on { color: #eaf0e8; border-bottom-color: #eaf0e8; }
.vxl-bench-route {
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: #6f7d72;
  white-space: nowrap;
}
.vxl-code {
  margin: 0;
  padding: 18px 16px;
  overflow-x: auto;
  font-size: 12.5px;
  line-height: 1.72;
  tab-size: 2;
}
.vxl-code code { font-family: var(--mono); white-space: pre; }
.vxl-tok-com { color: var(--code-dim); }
.vxl-tok-str { color: var(--code-str); }
.vxl-tok-kw { color: var(--code-kw); }
.vxl-tok-num { color: var(--code-num); }

.vxl-bench-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-top: 1px solid #242a26;
}
.vxl-bench-foot .vxl-mono { color: #6f7d72; }
.vxl-copy {
  font-family: var(--mono);
  font-size: 10.5px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: #cfd6cd;
  border: 1px solid #2f3833;
  padding: 4px 8px;
  transition: color 0.14s ease, border-color 0.14s ease;
}
.vxl-copy:hover { color: #fff; border-color: #59655e; }

.vxl-panel-note {
  font-size: 0.82rem;
  color: var(--muted);
}

/* ---------- band: compatibility ---------- */
.vxl-band {
  border-top: 1px solid var(--rule);
  border-bottom: 1px solid var(--rule);
  background: var(--surface);
}
.vxl-compat {
  display: flex;
  align-items: center;
  gap: clamp(20px, 3vw, 44px);
  min-height: 64px;
  padding: 14px 0;
  flex-wrap: wrap;
}
.vxl-compat-label { color: var(--muted); white-space: nowrap; }
.vxl-clients {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0;
}
.vxl-clients li {
  font-size: 0.86rem;
  color: var(--body);
  padding: 0 18px;
  border-left: 1px solid var(--rule);
}
.vxl-clients li:first-child { padding-left: 0; border-left: 0; }

/* ---------- sections ---------- */
.vxl-section {
  padding: clamp(64px, 8vw, 104px) 0;
  border-bottom: 1px solid var(--rule);
}
.vxl-section-tight { padding: clamp(52px, 6vw, 76px) 0; }
.vxl-section-alt { background: var(--surface); }

.vxl-split {
  display: grid;
  grid-template-columns: minmax(0, 4fr) minmax(0, 8fr);
  gap: clamp(28px, 4.5vw, 72px);
  align-items: start;
}

.vxl-split-head {
  display: flex;
  flex-direction: column;
  gap: 14px;
  position: sticky;
  top: calc(var(--nav-h) + 28px);
}
.vxl-split-head h2 {
  font-family: var(--serif);
  font-weight: 400;
  font-size: clamp(1.7rem, 2.5vw, 2.35rem);
  line-height: 1.14;
  letter-spacing: -0.022em;
}

/* ---------- capability ledger ---------- */
.vxl-ledger { display: flex; flex-direction: column; }

.vxl-row {
  display: grid;
  grid-template-columns: 120px minmax(0, 1fr);
  gap: 20px;
  padding: 22px 0;
  border-top: 1px solid var(--rule);
  transition: background-color 0.16s ease;
}
.vxl-row:last-of-type { border-bottom: 1px solid var(--rule); }
.vxl-row:hover { background: var(--surface); }
.vxl-row-body h3 {
  font-size: 1.02rem;
  font-weight: 600;
  letter-spacing: -0.01em;
  margin-bottom: 6px;
}
.vxl-row-body p { color: var(--body); font-size: 0.92rem; max-width: 58ch; }

.vxl-diagram {
  border: 1px solid var(--rule);
  border-top: 0;
  background: var(--surface);
  padding: 18px 16px 10px;
}
.vxl-diagram svg { width: 100%; height: auto; color: var(--rule); display: block; }
.vxl-diagram svg.vxl-diagram-portrait { display: none; }
.vxl-diagram-text text {
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: 0.04em;
  fill: var(--muted);
}

.vxl-proto {
  border: 1px solid var(--rule);
  border-top: 0;
  background: var(--surface);
  padding: 18px 20px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 18px;
  align-items: center;
}
.vxl-proto ul { display: flex; flex-wrap: wrap; gap: 8px; }
.vxl-proto code {
  display: inline-block;
  font-size: 11.5px;
  color: var(--body);
  border: 1px solid var(--rule);
  padding: 5px 9px;
  background: var(--paper);
}
.vxl-proto code b { color: var(--ink); font-weight: 600; }

/* ---------- integrate ---------- */
.vxl-endpoint {
  display: flex;
  flex-direction: column;
  gap: 10px;
  align-self: start;
}
.vxl-endpoint-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border: 1px solid var(--ink);
  background: var(--surface);
  padding: 10px 10px 10px 14px;
}
.vxl-endpoint-box code {
  font-size: 12.5px;
  color: var(--ink);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.vxl-endpoint-box .vxl-copy { color: var(--body); border-color: var(--rule); }
.vxl-endpoint-box .vxl-copy:hover { color: var(--ink); border-color: var(--ink); }

.vxl-steps {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: clamp(20px, 3vw, 40px);
  margin-top: clamp(36px, 5vw, 64px);
}
.vxl-step {
  border-top: 1px solid var(--ink);
  padding-top: 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.vxl-step h3 { font-size: 1rem; font-weight: 600; letter-spacing: -0.01em; }
.vxl-step p:last-child { color: var(--body); font-size: 0.9rem; }

/* ---------- compare table ---------- */
.vxl-table { border-top: 1px solid var(--ink); }
.vxl-tr {
  display: grid;
  grid-template-columns: minmax(120px, 1.1fr) minmax(120px, 1fr) minmax(140px, 1.25fr);
  gap: 16px;
  padding: 15px 12px;
  border-bottom: 1px solid var(--rule);
  font-size: 0.9rem;
  align-items: baseline;
}
.vxl-tr:hover { background: var(--surface); }
.vxl-tr-head {
  font-family: var(--mono);
  font-size: 10.5px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--muted);
  border-bottom-color: var(--rule);
}
.vxl-tr > span:first-child { color: var(--body); }
.vxl-tr-us {
  color: var(--ink);
  font-weight: 500;
  border-left: 1px solid var(--rule);
  padding-left: 16px;
}
.vxl-tr-head .vxl-tr-us { font-weight: 400; color: var(--ink); }

/* ---------- providers ---------- */
.vxl-roster { border-top: 1px solid var(--rule); }
.vxl-roster li {
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr) auto;
  align-items: center;
  gap: 14px;
  padding: 13px 2px;
  border-bottom: 1px solid var(--rule);
}
.vxl-roster li.is-muted { opacity: 0.62; }
.vxl-provider-mark {
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  border: 1px solid var(--rule);
  color: var(--c, var(--muted));
  font-family: var(--mono);
  font-size: 11px;
  background: var(--surface);
}
.vxl-provider-name { font-size: 0.94rem; }
.vxl-provider-state {
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--muted);
}

/* ---------- faq ---------- */
.vxl-faq { border-top: 1px solid var(--ink); }
.vxl-faq details { border-bottom: 1px solid var(--rule); }
.vxl-faq summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 18px 2px;
  cursor: pointer;
  font-size: 0.98rem;
  font-weight: 500;
  list-style: none;
}
.vxl-faq summary::-webkit-details-marker { display: none; }
.vxl-faq summary span {
  position: relative;
  width: 12px;
  height: 12px;
  flex: none;
}
.vxl-faq summary span::before,
.vxl-faq summary span::after {
  content: "";
  position: absolute;
  left: 0;
  top: 5.5px;
  width: 12px;
  height: 1px;
  background: var(--muted);
  transition: transform 0.16s ease;
}
.vxl-faq summary span::after { transform: rotate(90deg); }
.vxl-faq details[open] summary span::after { transform: rotate(0deg); }
.vxl-faq details p {
  padding: 0 2px 20px;
  color: var(--body);
  font-size: 0.92rem;
  max-width: 70ch;
}

/* ---------- cta ---------- */
.vxl-cta-section {
  padding: clamp(56px, 7vw, 88px) 0;
  border-bottom: 1px solid var(--rule);
}
.vxl-cta {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: clamp(24px, 4vw, 56px);
  align-items: center;
}
.vxl-cta-title {
  font-family: var(--serif);
  font-weight: 400;
  font-size: clamp(1.9rem, 3.2vw, 3rem);
  line-height: 1.08;
  letter-spacing: -0.026em;
  margin: 14px 0 12px;
}
.vxl-cta-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 18px;
  justify-content: flex-end;
}

/* ---------- footer ---------- */
.vxl-footer { background: var(--paper); }
.vxl-footer-main {
  display: flex;
  justify-content: space-between;
  gap: 32px;
  padding: clamp(36px, 5vw, 56px) 0 28px;
  border-bottom: 1px solid var(--rule);
}
.vxl-footer-brand { display: flex; flex-direction: column; gap: 12px; }
.vxl-footer-links { display: flex; flex-wrap: wrap; gap: 22px; align-items: flex-start; }
.vxl-footer-links a { font-size: 0.86rem; color: var(--body); }
.vxl-footer-links a:hover { color: var(--ink); border-bottom: 1px solid var(--ink); }
.vxl-footer-bottom {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 0 28px;
  font-size: 0.78rem;
  color: var(--muted);
}

/* ---------- toast ---------- */
.vxl-toast {
  position: fixed;
  left: 50%;
  bottom: 28px;
  transform: translateX(-50%);
  background: var(--ink);
  color: var(--paper);
  font-size: 0.82rem;
  padding: 9px 16px;
  z-index: 60;
}
.vxl-fade-enter-active, .vxl-fade-leave-active { transition: opacity 0.16s ease; }
.vxl-fade-enter-from, .vxl-fade-leave-to { opacity: 0; }

/* ---------- entrance: once, on load ---------- */
@media (prefers-reduced-motion: no-preference) {
  .vxl-hero-copy > *,
  .vxl-hero-panel > * {
    animation: vxl-rise 0.5s cubic-bezier(0.22, 0.61, 0.36, 1) both;
  }
  .vxl-hero-copy > :nth-child(2) { animation-delay: 0.05s; }
  .vxl-hero-copy > :nth-child(3) { animation-delay: 0.1s; }
  .vxl-hero-copy > :nth-child(4) { animation-delay: 0.14s; }
  .vxl-hero-copy > :nth-child(5) { animation-delay: 0.18s; }
  .vxl-hero-panel > :nth-child(1) { animation-delay: 0.1s; }
  .vxl-hero-panel > :nth-child(2) { animation-delay: 0.18s; }
}

@keyframes vxl-rise {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

@media (prefers-reduced-motion: reduce) {
  .vxl *,
  .vxl *::before,
  .vxl *::after {
    animation: none !important;
    transition: none !important;
  }
}

/* ---------- responsive ---------- */
@media (max-width: 1080px) {
  .vxl-hero-grid { grid-template-columns: minmax(0, 1fr); gap: 40px; }
  .vxl-hero { min-height: 0; padding-top: 48px; }
  .vxl-split { grid-template-columns: minmax(0, 1fr); }
  .vxl-split-head { position: static; }
  .vxl-cta { grid-template-columns: minmax(0, 1fr); }
  .vxl-cta-actions { justify-content: flex-start; }
}

@media (max-width: 860px) {
  .vxl-links { display: none; }
  .vxl-hide-sm { display: none; }
  .vxl-diagram svg.vxl-diagram-landscape { display: none; }
  .vxl-diagram svg.vxl-diagram-portrait { display: block; }
  .vxl-steps { grid-template-columns: minmax(0, 1fr); gap: 26px; }
  .vxl-proto { grid-template-columns: minmax(0, 1fr); }
  .vxl-facts li { padding: 0 12px; }
}

@media (max-width: 640px) {
  .vxl { font-size: 15px; }
  .vxl-hide-xs { display: none; }
  .vxl-nav-inner { gap: 12px; }
  .vxl-hero-actions { gap: 14px; }
  .vxl-hero-actions .vxl-btn,
  .vxl-cta-actions .vxl-btn { width: 100%; }
  .vxl-facts { gap: 10px 0; }
  .vxl-facts li { font-size: 10px; }
  .vxl-row { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .vxl-tr {
    grid-template-columns: minmax(0, 1fr);
    gap: 6px;
    padding: 14px 2px;
  }
  .vxl-tr-head { display: none; }
  .vxl-tr-us {
    border-left: 0;
    padding-left: 0;
    border-top: 1px solid var(--rule-soft);
    padding-top: 6px;
  }
  .vxl-tr-us::before {
    content: attr(data-label) " · ";
    font-family: var(--mono);
    font-size: 10px;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    color: var(--muted);
  }
  .vxl-clients li { padding: 0 12px; font-size: 0.8rem; }
  .vxl-footer-main { flex-direction: column; }
  .vxl-footer-bottom { flex-direction: column; gap: 6px; }
  .vxl-bench-route { display: none; }
  .vxl-code { font-size: 10.5px; line-height: 1.7; padding: 14px 12px; }
  .vxl-diagram svg.vxl-diagram-landscape { display: none; }
  .vxl-diagram svg.vxl-diagram-portrait { display: block; }
}
</style>
