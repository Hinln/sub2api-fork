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
    <header class="vxl-nav" :class="{ 'is-stuck': scrolled }">
      <div class="vxl-wrap vxl-nav-inner">
        <router-link to="/" class="vxl-brand" :aria-label="siteName">
          <span class="vxl-brand-mark">
            <img :src="siteLogo || '/logo.svg'" alt="" />
          </span>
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
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="vxl-link-btn vxl-hide-sm"
          >
            {{ t('nav.modelPlaza') }}
          </router-link>
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="vxl-link-btn vxl-hide-sm"
          >
            {{ t('home.docs') }}
          </a>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="vxl-btn vxl-btn-ghost vxl-btn-sm vxl-hide-xs"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
          <router-link
            v-if="!isAuthenticated"
            :to="ctaPath"
            class="vxl-btn vxl-btn-primary vxl-btn-sm"
          >
            {{ t('home.getStarted') }}
          </router-link>
        </div>
      </div>
    </header>

    <main>
      <!-- Hero -->
      <section class="vxl-hero">
        <div class="vxl-hero-bg" aria-hidden="true">
          <span class="vxl-glow vxl-glow-a"></span>
          <span class="vxl-glow vxl-glow-b"></span>
          <span class="vxl-blueprint"></span>
        </div>

        <div class="vxl-wrap vxl-hero-grid">
          <div class="vxl-hero-copy" data-reveal>
            <p class="vxl-pill">
              <span class="vxl-pill-dot"></span>
              {{ t('home.badge') }}
            </p>
            <h1>
              <span>{{ t('home.heroLine1') }}</span>
              <span class="vxl-accent">{{ t('home.heroLine2') }}</span>
            </h1>
            <p class="vxl-lead">{{ t('home.heroDescription') }}</p>

            <div class="vxl-hero-cta">
              <router-link :to="ctaPath" class="vxl-btn vxl-btn-primary vxl-btn-lg">
                {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
                <svg viewBox="0 0 16 16" aria-hidden="true">
                  <path d="M3 8h9M8.5 4l4 4-4 4" />
                </svg>
              </router-link>
              <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="vxl-btn vxl-btn-ghost vxl-btn-lg">
                {{ t('home.viewDocs') }}
              </a>
              <a v-else href="#integrate" class="vxl-btn vxl-btn-ghost vxl-btn-lg">
                {{ t('home.heroSecondary') }}
              </a>
            </div>

            <ul class="vxl-tags">
              <li><span class="vxl-tick" aria-hidden="true"></span>{{ t('home.tags.subscriptionToApi') }}</li>
              <li><span class="vxl-tick" aria-hidden="true"></span>{{ t('home.tags.stickySession') }}</li>
              <li><span class="vxl-tick" aria-hidden="true"></span>{{ t('home.tags.realtimeBilling') }}</li>
            </ul>
          </div>

          <div class="vxl-hero-visual" data-reveal>
            <div class="vxl-orbit" aria-hidden="true">
              <span class="vxl-orbit-ring vxl-orbit-ring-1"></span>
              <span class="vxl-orbit-ring vxl-orbit-ring-2"></span>
              <span class="vxl-orbit-ring vxl-orbit-ring-3"></span>
            </div>

            <div class="terminal-container vxl-bench">
              <div class="vxl-bench-top">
                <span class="vxl-bench-dots" aria-hidden="true"><i></i><i></i><i></i></span>
                <span class="vxl-bench-title">{{ t('home.bench.title') }}</span>
                <span class="vxl-bench-status"><i></i>{{ t('home.bench.status') }}</span>
              </div>

              <div class="vxl-bench-tabs" role="tablist">
                <button
                  type="button"
                  role="tab"
                  :aria-selected="lang === 'curl'"
                  :class="{ 'is-active': lang === 'curl' }"
                  @click="lang = 'curl'"
                >
                  {{ t('home.bench.tabCurl') }}
                </button>
                <button
                  type="button"
                  role="tab"
                  :aria-selected="lang === 'python'"
                  :class="{ 'is-active': lang === 'python' }"
                  @click="lang = 'python'"
                >
                  {{ t('home.bench.tabPython') }}
                </button>
                <span class="vxl-bench-latency">{{ t('home.bench.latency') }}</span>
              </div>

              <pre class="vxl-code"><code v-html="highlightedCode"></code></pre>

              <div class="vxl-bench-foot">
                <p>{{ t('home.bench.caption') }}</p>
                <button type="button" class="vxl-copy" @click="copy(currentSnippet)">
                  {{ t('home.bench.copy') }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <div class="vxl-wrap vxl-compat" data-reveal>
          <p>{{ t('home.compat.label') }}</p>
          <div class="vxl-compat-list" aria-label="Compatible clients">
            <span>Claude Code</span>
            <span>Cursor</span>
            <span>Cline</span>
            <span>Cherry Studio</span>
            <span>OpenAI SDK</span>
            <span>Anthropic SDK</span>
          </div>
        </div>
      </section>

      <!-- Features -->
      <section id="features" class="vxl-section">
        <div class="vxl-wrap">
          <div class="vxl-sec-head" data-reveal>
            <p class="vxl-eyebrow">Features</p>
            <h2>{{ t('home.featuresTitle') }}</h2>
            <p class="vxl-sec-sub">{{ t('home.featuresSubtitle') }}</p>
          </div>

          <div class="vxl-features">
            <article class="vxl-card" data-reveal>
              <span class="vxl-card-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                  <rect x="3" y="4" width="18" height="6" rx="2" />
                  <rect x="3" y="14" width="18" height="6" rx="2" />
                  <path d="M7 7h.01M7 17h.01" stroke-linecap="round" />
                </svg>
              </span>
              <h3>{{ t('home.features.unifiedGateway') }}</h3>
              <p>{{ t('home.features.unifiedGatewayDesc') }}</p>
              <span class="vxl-card-meta">Anthropic · OpenAI</span>
            </article>

            <article class="vxl-card" data-reveal>
              <span class="vxl-card-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                  <path d="M12 3l7 3v6c0 4-3 7-7 9-4-2-7-5-7-9V6l7-3z" stroke-linejoin="round" />
                  <path d="M9 12l2 2 4-4" stroke-linecap="round" stroke-linejoin="round" />
                </svg>
              </span>
              <h3>{{ t('home.features.multiAccount') }}</h3>
              <p>{{ t('home.features.multiAccountDesc') }}</p>
              <span class="vxl-card-meta">{{ t('home.tags.stickySession') }}</span>
            </article>

            <article class="vxl-card" data-reveal>
              <span class="vxl-card-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                  <path d="M4 19V9m5 10V5m5 14v-7m5 7V8" stroke-linecap="round" />
                </svg>
              </span>
              <h3>{{ t('home.features.balanceQuota') }}</h3>
              <p>{{ t('home.features.balanceQuotaDesc') }}</p>
              <span class="vxl-card-meta">{{ t('home.tags.realtimeBilling') }}</span>
            </article>
          </div>

          <div class="vxl-protocol" data-reveal>
            <div>
              <h3>{{ t('home.compat.note') }}</h3>
              <p>{{ t('home.bench.caption') }}</p>
            </div>
            <div class="vxl-proto">
              <code><b>POST</b> /v1/messages</code>
              <code><b>POST</b> /v1/chat/completions</code>
              <code><b>POST</b> /v1/responses</code>
            </div>
          </div>
        </div>
      </section>

      <!-- Integrate -->
      <section id="integrate" class="vxl-section vxl-section-alt">
        <div class="vxl-wrap vxl-integrate">
          <div class="vxl-integrate-copy" data-reveal>
            <p class="vxl-eyebrow">Quick start</p>
            <h2>{{ t('home.steps.title') }}</h2>
            <p class="vxl-sec-sub">{{ t('home.steps.subtitle') }}</p>

            <div class="vxl-endpoint">
              <div class="vxl-endpoint-head">
                <span>{{ t('home.steps.endpoint') }}</span>
                <span class="vxl-mono">BASE_URL</span>
              </div>
              <div class="vxl-endpoint-box">
                <code>{{ apiBase }}</code>
                <button type="button" class="vxl-copy" @click="copy(apiBase)">
                  {{ t('home.steps.copy') }}
                </button>
              </div>
              <p>{{ t('home.steps.endpointNote') }}</p>
            </div>
          </div>

          <ol class="vxl-steps">
            <li data-reveal>
              <span class="vxl-step-n">01</span>
              <div>
                <h3>{{ t('home.steps.oneTitle') }}</h3>
                <p>{{ t('home.steps.oneDesc') }}</p>
              </div>
            </li>
            <li data-reveal>
              <span class="vxl-step-n">02</span>
              <div>
                <h3>{{ t('home.steps.twoTitle') }}</h3>
                <p>{{ t('home.steps.twoDesc') }}</p>
              </div>
            </li>
            <li data-reveal>
              <span class="vxl-step-n">03</span>
              <div>
                <h3>{{ t('home.steps.threeTitle') }}</h3>
                <p>{{ t('home.steps.threeDesc') }}</p>
              </div>
            </li>
          </ol>
        </div>
      </section>

      <!-- Comparison -->
      <section id="compare" class="vxl-section">
        <div class="vxl-wrap">
          <div class="vxl-sec-head vxl-sec-head-row" data-reveal>
            <div>
              <p class="vxl-eyebrow">Compare</p>
              <h2>{{ t('home.comparison.title') }}</h2>
            </div>
            <p class="vxl-sec-sub">{{ t('home.compat.label') }}</p>
          </div>

          <div class="vxl-table" role="table" data-reveal>
            <div class="vxl-tr vxl-tr-head" role="row">
              <span role="columnheader">{{ t('home.comparison.headers.feature') }}</span>
              <span role="columnheader">{{ t('home.comparison.headers.official') }}</span>
              <span role="columnheader" class="vxl-tr-us">{{ t('home.comparison.headers.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.pricing.feature') }}</span>
              <span role="cell" :data-label="t('home.comparison.headers.official')">{{ t('home.comparison.items.pricing.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.pricing.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.models.feature') }}</span>
              <span role="cell" :data-label="t('home.comparison.headers.official')">{{ t('home.comparison.items.models.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.models.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.management.feature') }}</span>
              <span role="cell" :data-label="t('home.comparison.headers.official')">{{ t('home.comparison.items.management.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.management.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.stability.feature') }}</span>
              <span role="cell" :data-label="t('home.comparison.headers.official')">{{ t('home.comparison.items.stability.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.stability.us') }}</span>
            </div>
            <div class="vxl-tr" role="row">
              <span role="cell">{{ t('home.comparison.items.control.feature') }}</span>
              <span role="cell" :data-label="t('home.comparison.headers.official')">{{ t('home.comparison.items.control.official') }}</span>
              <span role="cell" class="vxl-tr-us" :data-label="t('home.comparison.headers.us')">{{ t('home.comparison.items.control.us') }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- Providers -->
      <section id="models" class="vxl-section vxl-section-alt vxl-section-tight">
        <div class="vxl-wrap">
          <div class="vxl-sec-head vxl-sec-head-row" data-reveal>
            <div>
              <p class="vxl-eyebrow">Models</p>
              <h2>{{ t('home.providers.title') }}</h2>
            </div>
            <p class="vxl-sec-sub">{{ t('home.providers.description') }}</p>
          </div>

          <div class="vxl-providers">
            <div class="vxl-provider" data-reveal>
              <span class="vxl-provider-mark" style="--c: #d97757">C</span>
              <h3>{{ t('home.providers.claude') }}</h3>
              <p>Sonnet · Opus · Haiku</p>
              <span class="vxl-provider-badge">{{ t('home.providers.supported') }}</span>
            </div>
            <div class="vxl-provider" data-reveal>
              <span class="vxl-provider-mark" style="--c: #10a37f">G</span>
              <h3>GPT</h3>
              <p>GPT-5 · GPT-4.1 · o3</p>
              <span class="vxl-provider-badge">{{ t('home.providers.supported') }}</span>
            </div>
            <div class="vxl-provider" data-reveal>
              <span class="vxl-provider-mark" style="--c: #4285f4">G</span>
              <h3>{{ t('home.providers.gemini') }}</h3>
              <p>2.5 Pro · 2.5 Flash</p>
              <span class="vxl-provider-badge">{{ t('home.providers.supported') }}</span>
            </div>
            <div class="vxl-provider" data-reveal>
              <span class="vxl-provider-mark" style="--c: #6b7280">A</span>
              <h3>{{ t('home.providers.antigravity') }}</h3>
              <p>Gemini 3 系列</p>
              <span class="vxl-provider-badge">{{ t('home.providers.supported') }}</span>
            </div>
            <div class="vxl-provider is-muted" data-reveal>
              <span class="vxl-provider-mark" style="--c: #9ca3af">+</span>
              <h3>{{ t('home.providers.more') }}</h3>
              <p>Grok · Qwen · Llama</p>
              <span class="vxl-provider-badge vxl-badge-soon">{{ t('home.providers.soon') }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- FAQ -->
      <section id="faq" class="vxl-section">
        <div class="vxl-wrap vxl-faq">
          <div class="vxl-faq-head" data-reveal>
            <p class="vxl-eyebrow">FAQ</p>
            <h2>{{ t('home.faq.title') }}</h2>
            <p class="vxl-sec-sub">{{ t('home.faq.subtitle') }}</p>
          </div>

          <div class="vxl-faq-list" data-reveal>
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
      <section class="vxl-section vxl-section-tight">
        <div class="vxl-wrap">
          <div class="vxl-cta" data-reveal>
            <div class="vxl-cta-glow" aria-hidden="true"></div>
            <p class="vxl-eyebrow">Get started</p>
            <h2>{{ t('home.cta.title') }}</h2>
            <p>{{ t('home.cta.description') }}</p>
            <div class="vxl-cta-actions">
              <router-link :to="isAuthenticated ? dashboardPath : ctaPath" class="vxl-btn vxl-btn-primary vxl-btn-lg">
                {{ isAuthenticated ? t('home.goToDashboard') : t('home.cta.button') }}
                <svg viewBox="0 0 16 16" aria-hidden="true">
                  <path d="M3 8h9M8.5 4l4 4-4 4" />
                </svg>
              </router-link>
              <router-link :to="isAuthenticated ? dashboardPath : '/login'" class="vxl-btn vxl-btn-ghost vxl-btn-lg">
                {{ t('home.login') }}
              </router-link>
            </div>
          </div>
        </div>
      </section>

      <!-- Footer -->
      <footer class="vxl-footer">
        <div class="vxl-wrap vxl-footer-main">
          <div class="vxl-footer-brand">
            <router-link to="/" class="vxl-brand">
              <span class="vxl-brand-mark">
                <img :src="siteLogo || '/logo.svg'" alt="" />
              </span>
              <span class="vxl-brand-name">{{ siteName }}</span>
            </router-link>
            <p>{{ siteSubtitle }}</p>
          </div>

          <nav class="vxl-footer-links" aria-label="Footer">
            <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
            <a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub</a>
            <a href="#features">{{ t('home.nav.features') }}</a>
            <a href="#faq">{{ t('home.nav.faq') }}</a>
          </nav>
        </div>

        <div class="vxl-wrap vxl-footer-bottom">
          <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
          <p>Built on sub2api · LGPL-3.0</p>
        </div>
      </footer>
    </main>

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

let observer: IntersectionObserver | undefined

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

  if (typeof IntersectionObserver !== 'undefined') {
    observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            entry.target.classList.add('is-in')
            observer?.unobserve(entry.target)
          }
        })
      },
      { threshold: 0.12, rootMargin: '0px 0px -6% 0px' },
    )
    document.querySelectorAll('.vxl [data-reveal]').forEach((el) => observer?.observe(el))
  } else {
    document.querySelectorAll('.vxl [data-reveal]').forEach((el) => el.classList.add('is-in'))
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  observer?.disconnect()
  clearTimeout(toastTimer)
})
</script>

<style scoped>
/* =========================================================
   Vexlune-style light landing
   ========================================================= */
.vxl {
  --paper: #fafaf8;
  --surface: #ffffff;
  --ink: #18201c;
  --body: #4a544d;
  --muted: #6f7a72;
  --line: #e4e7e0;
  --line-soft: #eef0ea;
  --blue: #365cf5;
  --blue-600: #2445cf;
  --blue-soft: #eef1ff;
  --radius: 16px;

  position: relative;
  min-height: 100vh;
  background: var(--paper);
  color: var(--ink);
  color-scheme: light;
  font-family: Inter, -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif;
  font-size: 15px;
  line-height: 1.7;
  -webkit-font-smoothing: antialiased;
  overflow-x: hidden;
}

.vxl *,
.vxl *::before,
.vxl *::after { box-sizing: border-box; }
/* zero-specificity resets so component rules can set their own spacing */
.vxl :where(h1, h2, h3, p) { margin: 0; }
.vxl h1, .vxl h2, .vxl h3 { text-wrap: balance; letter-spacing: -0.02em; }
.vxl p { text-wrap: pretty; }
.vxl :where(ul, ol) { margin: 0; padding: 0; list-style: none; }
.vxl a { color: inherit; text-decoration: none; }
.vxl button { font: inherit; color: inherit; background: none; border: 0; cursor: pointer; }
.vxl code, .vxl pre { font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', monospace; }
.vxl :focus-visible { outline: 3px solid rgba(54, 92, 245, 0.45); outline-offset: 3px; border-radius: 6px; }

.vxl-wrap {
  width: min(1160px, calc(100% - 80px));
  margin-inline: auto;
}

/* ---------- nav ---------- */
.vxl-nav {
  position: sticky;
  top: 0;
  z-index: 30;
  background: rgba(250, 250, 248, 0.82);
  backdrop-filter: blur(14px) saturate(140%);
  border-bottom: 1px solid transparent;
  transition: border-color 0.25s, background 0.25s, box-shadow 0.25s;
}
.vxl-nav.is-stuck {
  background: rgba(250, 250, 248, 0.94);
  border-bottom-color: var(--line);
  box-shadow: 0 8px 24px -20px rgba(24, 32, 28, 0.35);
}
.vxl-nav-inner {
  display: flex;
  align-items: center;
  gap: 32px;
  height: 72px;
}
.vxl-brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  flex: none;
}
.vxl-brand-mark {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 9px;
  overflow: hidden;
  background: #fff;
  border: 1px solid var(--line);
}
.vxl-brand-mark img { width: 100%; height: 100%; object-fit: contain; }
.vxl-brand-name {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -0.02em;
}
.vxl-links {
  display: flex;
  align-items: center;
  gap: 26px;
  margin-left: 8px;
}
.vxl-links a {
  font-size: 13.5px;
  color: var(--body);
  transition: color 0.2s;
}
.vxl-links a:hover { color: var(--blue); }
.vxl-actions {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 10px;
}
.vxl-link-btn {
  font-size: 13px;
  color: var(--body);
  padding: 6px 2px;
}
.vxl-link-btn:hover { color: var(--blue); }
.vxl-lang {
  height: 30px;
  min-width: 38px;
  padding: 0 9px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: #fff;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--body);
  letter-spacing: 0.04em;
  transition: border-color 0.2s, color 0.2s;
}
.vxl-lang:hover { border-color: #c8d0f0; color: var(--blue); }

/* ---------- buttons ---------- */
.vxl-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border-radius: 9px;
  font-weight: 600;
  white-space: nowrap;
  transition: background 0.2s, color 0.2s, border-color 0.2s, transform 0.2s, box-shadow 0.2s;
  border: 1px solid transparent;
}
.vxl-btn svg { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }
.vxl-btn-sm { height: 36px; padding: 0 14px; font-size: 13px; }
.vxl-btn-lg { height: 48px; padding: 0 22px; font-size: 14.5px; }
.vxl-btn-primary {
  background: var(--blue);
  color: #fff;
  box-shadow: 0 10px 22px -14px rgba(54, 92, 245, 0.9);
}
.vxl-btn-primary:hover { background: var(--blue-600); transform: translateY(-1px); box-shadow: 0 14px 26px -14px rgba(54, 92, 245, 0.95); }
.vxl-btn-ghost {
  background: var(--surface);
  color: var(--ink);
  border-color: var(--line);
}
.vxl-btn-ghost:hover { border-color: #cdd2eb; background: #fff; transform: translateY(-1px); }

/* ---------- hero ---------- */
.vxl-hero {
  position: relative;
  padding: 76px 0 0;
  isolation: isolate;
}
.vxl-hero-bg { position: absolute; inset: 0; z-index: -1; overflow: hidden; }
.vxl-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(90px);
  opacity: 0.55;
}
.vxl-glow-a {
  width: 620px; height: 520px;
  left: -160px; top: -220px;
  background: radial-gradient(circle, rgba(54, 92, 245, 0.22), transparent 62%);
}
.vxl-glow-b {
  width: 560px; height: 480px;
  right: -120px; top: -140px;
  background: radial-gradient(circle, rgba(120, 200, 255, 0.25), transparent 64%);
}
.vxl-blueprint {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(24, 32, 28, 0.045) 1px, transparent 1px),
    linear-gradient(90deg, rgba(24, 32, 28, 0.045) 1px, transparent 1px);
  background-size: 64px 64px;
  mask-image: radial-gradient(ellipse 80% 60% at 50% 0%, #000 10%, transparent 72%);
  -webkit-mask-image: radial-gradient(ellipse 80% 60% at 50% 0%, #000 10%, transparent 72%);
}

.vxl-hero-grid {
  display: grid;
  grid-template-columns: 1.02fr 0.98fr;
  gap: 64px;
  align-items: center;
}
.vxl-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 5px 12px 5px 10px;
  border: 1px solid var(--line);
  border-radius: 100px;
  background: rgba(255, 255, 255, 0.7);
  font-size: 11.5px;
  letter-spacing: 0.02em;
  color: var(--body);
}
.vxl-pill-dot {
  width: 6px; height: 6px; border-radius: 50%;
  background: var(--blue);
  box-shadow: 0 0 0 3px rgba(54, 92, 245, 0.14);
}
.vxl-hero h1 {
  margin-top: 26px;
  font-size: clamp(40px, 4.4vw, 58px);
  line-height: 1.16;
  font-weight: 680;
  letter-spacing: -0.035em;
  display: grid;
  gap: 2px;
}
.vxl-accent { color: var(--blue); }
.vxl-lead {
  margin-top: 22px;
  max-width: 30em;
  font-size: 16px;
  line-height: 1.85;
  color: var(--body);
}
.vxl-hero-cta { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 30px; }
.vxl .vxl-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 22px;
  margin-top: 26px;
  font-size: 12.5px;
  color: var(--muted);
}
.vxl-tags li { display: inline-flex; align-items: center; gap: 7px; }
.vxl-tick {
  width: 14px; height: 14px;
  border-radius: 50%;
  background: var(--blue-soft);
  border: 1px solid #d5ddff;
  position: relative;
}
.vxl-tick::after {
  content: "";
  position: absolute;
  left: 4px; top: 3px;
  width: 4px; height: 7px;
  border: solid var(--blue);
  border-width: 0 1.5px 1.5px 0;
  transform: rotate(42deg);
}

/* hero visual */
.vxl-hero-visual { position: relative; }
.vxl-orbit { position: absolute; inset: -14% -10%; z-index: -1; }
.vxl-orbit-ring {
  position: absolute;
  left: 50%; top: 50%;
  translate: -50% -50%;
  border-radius: 50%;
  border: 1px solid rgba(54, 92, 245, 0.1);
}
.vxl-orbit-ring-1 { width: 78%; height: 78%; }
.vxl-orbit-ring-2 { width: 96%; height: 96%; border-style: dashed; border-color: rgba(24, 32, 28, 0.1); }
.vxl-orbit-ring-3 { width: 118%; height: 118%; border-color: rgba(24, 32, 28, 0.05); }

.vxl-bench {
  position: relative;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 14px;
  box-shadow:
    0 30px 60px -30px rgba(24, 32, 28, 0.28),
    0 2px 6px -2px rgba(24, 32, 28, 0.06);
  overflow: hidden;
  min-width: 0;
}
.vxl-bench-top {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--line-soft);
  background: #fcfcfa;
}
.vxl-bench-dots { display: flex; gap: 5px; }
.vxl-bench-dots i { width: 8px; height: 8px; border-radius: 50%; background: #e2e5de; }
.vxl-bench-dots i:first-child { background: #f0b4a8; }
.vxl-bench-dots i:nth-child(2) { background: #f2d59b; }
.vxl-bench-dots i:nth-child(3) { background: #b6ddb0; }
.vxl-bench-title { font-size: 12px; color: var(--muted); }
.vxl-bench-status {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: #1a7f4b;
  background: #ebf8f0;
  border: 1px solid #cdeedd;
  border-radius: 100px;
  padding: 2px 9px;
}
.vxl-bench-status i { width: 5px; height: 5px; border-radius: 50%; background: #22a35c; }
.vxl-bench-tabs {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 12px 0;
  border-bottom: 1px solid var(--line-soft);
}
.vxl-bench-tabs button {
  padding: 6px 10px 8px;
  font-size: 12px;
  color: var(--muted);
  border-bottom: 2px solid transparent;
  transition: color 0.2s, border-color 0.2s;
}
.vxl-bench-tabs button:hover { color: var(--ink); }
.vxl-bench-tabs button.is-active { color: var(--blue); border-bottom-color: var(--blue); }
.vxl-bench-latency {
  margin-left: auto;
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 10.5px;
  color: var(--muted);
}
.vxl-code {
  margin: 0;
  padding: 18px 20px;
  min-height: 278px;
  background: #fbfcfa;
  font-size: 12px;
  line-height: 1.95;
  overflow-x: auto;
  color: #2b3330;
}
.vxl-code :deep(.vxl-tok-com) { color: #8b968e; }
.vxl-code :deep(.vxl-tok-str) { color: #1a7f4b; }
.vxl-code :deep(.vxl-tok-kw) { color: #365cf5; }
.vxl-code :deep(.vxl-tok-num) { color: #b4761f; }
.vxl-bench-foot {
  display: flex;
  align-items: center;
  gap: 14px;
  justify-content: space-between;
  padding: 11px 16px;
  border-top: 1px solid var(--line-soft);
  background: #fcfcfa;
}
.vxl-bench-foot p { font-size: 11px; color: var(--muted); }
.vxl-copy {
  border: 1px solid var(--line);
  background: #fff;
  border-radius: 6px;
  padding: 5px 10px;
  font-size: 11px;
  color: var(--body);
  transition: 0.2s;
  flex: none;
}
.vxl-copy:hover { border-color: #c8d0f0; color: var(--blue); }

.vxl-compat {
  display: flex;
  align-items: center;
  gap: 32px;
  margin-top: 64px;
  padding: 22px 0;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}
.vxl-compat > p { font-size: 11.5px; color: var(--muted); white-space: nowrap; }
.vxl-compat-list {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 28px;
  font-size: 13px;
  color: #5f6a62;
  font-weight: 500;
}
.vxl-compat-list span { position: relative; }

/* ---------- sections ---------- */
.vxl-section { padding: 96px 0; }
.vxl-section-alt { background: #f4f5f0; border-block: 1px solid var(--line); }
.vxl-section-tight { padding: 72px 0; }
.vxl-eyebrow {
  font-size: 11px;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--blue);
  margin-bottom: 14px;
}
.vxl-sec-head { max-width: 560px; margin-bottom: 44px; }
.vxl-sec-head h2 { font-size: clamp(27px, 3vw, 36px); line-height: 1.32; font-weight: 650; }
.vxl-sec-sub { margin-top: 14px; color: var(--body); font-size: 14.5px; line-height: 1.8; }
.vxl-sec-head-row {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 48px;
  max-width: none;
}
.vxl-sec-head-row .vxl-sec-sub { margin-top: 0; max-width: 300px; text-align: right; }

/* features */
.vxl-features {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}
.vxl-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 28px 26px 24px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  transition: border-color 0.25s, transform 0.25s, box-shadow 0.25s;
}
.vxl-card:hover {
  border-color: #c9d2f5;
  transform: translateY(-3px);
  box-shadow: 0 22px 40px -32px rgba(24, 32, 28, 0.5);
}
.vxl-card-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 11px;
  background: var(--blue-soft);
  color: var(--blue);
  margin-bottom: 8px;
}
.vxl-card-icon svg { width: 20px; height: 20px; }
.vxl-card h3 { font-size: 16.5px; font-weight: 620; }
.vxl-card p { font-size: 13px; line-height: 1.8; color: var(--body); }
.vxl-card-meta {
  margin-top: auto;
  padding-top: 16px;
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 10.5px;
  color: var(--muted);
  letter-spacing: 0.02em;
}

.vxl-protocol {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 32px;
  margin-top: 16px;
  padding: 24px 28px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
}
.vxl-protocol h3 { font-size: 14.5px; font-weight: 620; }
.vxl-protocol p { margin-top: 4px; font-size: 12.5px; color: var(--muted); }
.vxl-proto { display: flex; flex-wrap: wrap; gap: 8px; }
.vxl-proto code {
  padding: 6px 10px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: #fbfcfa;
  font-size: 11.5px;
  color: var(--body);
}
.vxl-proto code b { color: var(--blue); font-weight: 600; margin-right: 6px; font-size: 10px; letter-spacing: 0.06em; }

/* integrate */
.vxl-integrate {
  display: grid;
  grid-template-columns: 0.92fr 1.08fr;
  gap: 72px;
  align-items: start;
}
.vxl-integrate h2 { font-size: clamp(27px, 3vw, 36px); line-height: 1.32; font-weight: 650; }
.vxl-endpoint {
  margin-top: 34px;
  padding: 20px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 14px;
}
.vxl-endpoint-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--body);
  margin-bottom: 12px;
}
.vxl-mono { font-family: 'SFMono-Regular', Consolas, monospace; font-size: 10px; color: var(--muted); letter-spacing: 0.08em; }
.vxl-endpoint-box {
  display: flex;
  align-items: center;
  gap: 12px;
  justify-content: space-between;
  padding: 11px 12px;
  border-radius: 9px;
  background: #f6f8f3;
  border: 1px solid #e2e7dc;
}
.vxl-endpoint-box code { font-size: 12px; color: #2f4a3c; overflow-wrap: anywhere; }
.vxl-endpoint > p { margin-top: 12px; font-size: 12px; line-height: 1.8; color: var(--muted); }

.vxl-steps { display: grid; gap: 8px; }
.vxl-steps li {
  position: relative;
  display: grid;
  grid-template-columns: 44px 1fr;
  gap: 18px;
  padding: 22px 0;
  border-bottom: 1px solid #dde2d6;
}
.vxl-steps li:not(:last-child)::before {
  content: "";
  position: absolute;
  left: 18px;
  top: 60px;
  bottom: -8px;
  width: 1px;
  background: linear-gradient(180deg, #d3dbc9, rgba(211, 219, 201, 0.1));
}
.vxl-steps li:first-child { padding-top: 4px; }
.vxl-steps li:last-child { border-bottom: 0; padding-bottom: 0; }
.vxl-step-n {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: var(--surface);
  border: 1px solid var(--line);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 11px;
  color: var(--blue);
}
.vxl-steps h3 { font-size: 15.5px; font-weight: 620; }
.vxl-steps p { margin-top: 5px; font-size: 13px; line-height: 1.8; color: var(--body); }

/* comparison */
.vxl-table {
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--surface);
  overflow: hidden;
}
.vxl-tr {
  display: grid;
  grid-template-columns: 1fr 1.25fr 1.25fr;
  border-bottom: 1px solid var(--line-soft);
}
.vxl-tr:last-child { border-bottom: 0; }
.vxl-tr > span {
  padding: 15px 22px;
  font-size: 13px;
  color: var(--body);
  border-left: 1px solid transparent;
}
.vxl-tr > span:first-child { color: var(--ink); font-weight: 550; }
.vxl-tr-head { background: #fcfcfa; }
.vxl-tr-head > span { font-size: 11.5px; letter-spacing: 0.04em; color: var(--muted); font-weight: 600; }
.vxl-tr-us {
  background: var(--blue-soft);
  color: #22307a !important;
  font-weight: 550;
  border-left: 1px solid #dfe5ff !important;
}
.vxl-tr-head .vxl-tr-us { color: var(--blue) !important; }

/* providers */
.vxl-providers {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
}
.vxl-provider {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  padding: 20px 18px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 12px;
  transition: border-color 0.25s, transform 0.25s;
}
.vxl-provider:hover { border-color: #c9d2f5; transform: translateY(-2px); }
.vxl-provider.is-muted { opacity: 0.62; }
.vxl-provider-mark {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  flex: none;
  border-radius: 10px;
  background: color-mix(in srgb, var(--c) 12%, #fff);
  border: 1px solid color-mix(in srgb, var(--c) 24%, #fff);
  color: var(--c);
  font-weight: 700;
  font-size: 14px;
}
.vxl-provider h3 { font-size: 14px; font-weight: 620; line-height: 1.3; }
.vxl-provider p { font-size: 11px; color: var(--muted); }
.vxl-provider-badge {
  margin-top: auto;
  font-size: 9.5px;
  padding: 2px 7px;
  border-radius: 100px;
  background: #eef7f1;
  border: 1px solid #d5ecdd;
  color: #23774c;
  white-space: nowrap;
}
.vxl-badge-soon { background: #f4f4f1; border-color: var(--line); color: var(--muted); }

/* faq */
.vxl-faq {
  display: grid;
  grid-template-columns: 0.8fr 1.2fr;
  gap: 72px;
  align-items: start;
}
.vxl-faq-head { position: sticky; top: 100px; }
.vxl-faq-head h2 { font-size: clamp(27px, 3vw, 36px); font-weight: 650; }
.vxl-faq-list { border-top: 1px solid var(--line); }
.vxl-faq-list details { border-bottom: 1px solid var(--line); }
.vxl-faq-list summary {
  position: relative;
  padding: 20px 36px 20px 0;
  font-size: 14.5px;
  font-weight: 550;
  cursor: pointer;
  list-style: none;
  transition: color 0.2s;
}
.vxl-faq-list summary::-webkit-details-marker { display: none; }
.vxl-faq-list summary:hover { color: var(--blue); }
.vxl-faq-list summary span {
  position: absolute;
  right: 4px;
  top: 50%;
  translate: 0 -50%;
  width: 14px;
  height: 14px;
}
.vxl-faq-list summary span::before,
.vxl-faq-list summary span::after {
  content: "";
  position: absolute;
  left: 50%;
  top: 50%;
  translate: -50% -50%;
  width: 11px;
  height: 1.5px;
  border-radius: 2px;
  background: var(--muted);
  transition: rotate 0.25s, opacity 0.25s;
}
.vxl-faq-list summary span::after { rotate: 90deg; }
.vxl-faq-list details[open] summary span::after { opacity: 0; }
.vxl-faq-list details[open] summary { color: var(--blue); }
.vxl-faq-list details p {
  padding: 0 40px 22px 0;
  font-size: 13.5px;
  line-height: 1.85;
  color: var(--body);
}

/* cta */
.vxl-cta {
  position: relative;
  overflow: hidden;
  padding: 56px 48px;
  border-radius: 20px;
  border: 1px solid #dfe4ff;
  background:
    radial-gradient(ellipse 70% 120% at 50% 0%, rgba(54, 92, 245, 0.1), transparent 70%),
    linear-gradient(180deg, #ffffff, #f7f8ff);
  text-align: center;
  isolation: isolate;
}
.vxl-cta-glow {
  position: absolute;
  left: 50%;
  top: -60%;
  width: 55%;
  aspect-ratio: 1;
  translate: -50% 0;
  background: radial-gradient(circle, rgba(54, 92, 245, 0.18), transparent 62%);
  filter: blur(40px);
  z-index: -1;
}
.vxl-cta h2 { font-size: clamp(26px, 3vw, 34px); font-weight: 650; }
.vxl-cta > p:not(.vxl-eyebrow) { margin-top: 12px; font-size: 14px; color: var(--body); }
.vxl-cta-actions { display: flex; justify-content: center; flex-wrap: wrap; gap: 12px; margin-top: 28px; }

/* footer */
.vxl-footer { border-top: 1px solid var(--line); background: #fbfbf8; padding: 44px 0 26px; }
.vxl-footer-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 32px;
  padding-bottom: 26px;
  border-bottom: 1px solid var(--line);
}
.vxl-footer-brand p { margin-top: 8px; font-size: 11.5px; color: var(--muted); }
.vxl-footer-links { display: flex; flex-wrap: wrap; gap: 24px; font-size: 12.5px; color: var(--body); }
.vxl-footer-links a:hover { color: var(--blue); }
.vxl-footer-bottom {
  display: flex;
  justify-content: space-between;
  gap: 24px;
  padding-top: 20px;
  font-size: 11px;
  color: var(--muted);
}

/* toast */
.vxl-toast {
  position: fixed;
  left: 50%;
  bottom: 28px;
  z-index: 60;
  translate: -50% 0;
  padding: 9px 16px;
  border-radius: 9px;
  background: var(--ink);
  color: #fff;
  font-size: 12.5px;
  box-shadow: 0 14px 30px -16px rgba(24, 32, 28, 0.6);
}
.vxl-fade-enter-active, .vxl-fade-leave-active { transition: opacity 0.2s, translate 0.2s; }
.vxl-fade-enter-from, .vxl-fade-leave-to { opacity: 0; translate: -50% 8px; }

/* reveal */
.vxl [data-reveal] {
  opacity: 0;
  transform: translateY(14px);
  transition: opacity 0.6s cubic-bezier(0.22, 0.61, 0.36, 1), transform 0.6s cubic-bezier(0.22, 0.61, 0.36, 1);
}
.vxl [data-reveal].is-in { opacity: 1; transform: none; }

/* ---------- responsive ---------- */
@media (max-width: 1080px) {
  .vxl-hero-grid { grid-template-columns: 1fr; gap: 44px; }
  .vxl-hero-visual { max-width: 640px; }
  .vxl-providers { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .vxl-integrate { grid-template-columns: 1fr; gap: 44px; }
  .vxl-faq { grid-template-columns: 1fr; gap: 28px; }
  .vxl-faq-head { position: static; }
}

@media (max-width: 900px) {
  .vxl-links { display: none; }
  .vxl-features { grid-template-columns: 1fr; }
  .vxl-protocol { flex-direction: column; align-items: flex-start; }
  .vxl-sec-head-row { flex-direction: column; align-items: flex-start; gap: 16px; }
  .vxl-sec-head-row .vxl-sec-sub { text-align: left; }
  .vxl-tr { grid-template-columns: 1fr 1fr 1fr; }
}

@media (max-width: 720px) {
  .vxl-wrap { width: calc(100% - 40px); }
  .vxl-nav-inner { height: 64px; gap: 12px; }
  .vxl-actions { gap: 8px; }
  .vxl-hide-sm { display: none; }
  .vxl-hero { padding-top: 44px; }
  .vxl-hero h1 { font-size: clamp(34px, 8.4vw, 44px); }
  .vxl-lead { font-size: 14.5px; }
  .vxl-tags { gap: 8px 16px; font-size: 11.5px; }
  .vxl-compat { flex-direction: column; align-items: flex-start; gap: 14px; }
  .vxl-section { padding: 64px 0; }
  .vxl-providers { grid-template-columns: 1fr 1fr; }
  .vxl-code { font-size: 11px; min-height: 250px; padding: 14px 14px; white-space: pre-wrap; overflow-wrap: anywhere; }
  .vxl-tr { grid-template-columns: 1fr; }
  .vxl-tr > span { padding: 10px 16px; }
  .vxl-tr-head { display: none; }
  .vxl-tr > span:first-child { padding-top: 16px; font-size: 13px; font-weight: 620; color: var(--ink); }
  .vxl-tr > span:last-child { padding-bottom: 16px; }
  .vxl-tr > span[data-label]::before {
    content: attr(data-label);
    display: block;
    margin-bottom: 2px;
    font-size: 9.5px;
    letter-spacing: 0.06em;
    color: var(--muted);
    text-transform: uppercase;
  }
  .vxl-tr-us { border-left: 0 !important; background: #f5f7ff; }
  .vxl-footer-main { flex-direction: column; align-items: flex-start; }
  .vxl-footer-bottom { flex-direction: column; gap: 6px; }
  .vxl-cta { padding: 40px 22px; }
}

@media (prefers-reduced-motion: reduce) {
  .vxl *, .vxl *::before, .vxl *::after {
    animation-duration: 0.001ms !important;
    transition-duration: 0.001ms !important;
  }
  .vxl [data-reveal] { opacity: 1; transform: none; }
}

@media (max-width: 520px) {
  .vxl-hide-xs { display: none; }
}
</style>
