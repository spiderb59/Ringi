<script setup lang="ts">
import { computed, onMounted, ref, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BASE_DOCUMENT_TITLE,
  fetchSystemMeta,
  formatDocumentTitle,
  isQAEnvironment,
  type MetaResponse,
} from './api/client'

const { t, locale } = useI18n()

const meta = ref<MetaResponse | null>(null)
const status = ref<'loading' | 'ready' | 'error'>('loading')

const isQA = computed(() => isQAEnvironment(meta.value))

watchEffect(() => {
  if (typeof document !== 'undefined') {
    document.title = formatDocumentTitle(BASE_DOCUMENT_TITLE, meta.value)
  }
})

function toggleLocale() {
  locale.value = locale.value === 'ja' ? 'en' : 'ja'
}

onMounted(async () => {
  try {
    meta.value = await fetchSystemMeta()
    status.value = 'ready'
  } catch {
    status.value = 'error'
  }
})
</script>

<template>
  <div v-if="isQA" class="qa-banner" role="region" aria-label="QA Environment" data-testid="qa-banner">
    <span class="qa-banner-label">
      <span aria-hidden="true">◆</span> QA ENVIRONMENT
    </span>
    <span class="qa-banner-detail">{{ t('app.qaBannerNotice') }}</span>
  </div>

  <main class="shell">
    <header class="shell-header">
      <div>
        <h1 class="brand-title">{{ t('app.name') }}</h1>
        <p class="brand-subtitle">{{ t('app.subtitle') }}</p>
      </div>
      <button type="button" class="locale-btn" @click="toggleLocale">
        {{ t('app.localeLabel') }}: {{ locale.toUpperCase() }}
      </button>
    </header>

    <section class="login-card" data-testid="login-shell">
      <h2 class="login-heading">{{ t('login.heading') }}</h2>
      <p class="login-desc">{{ t('login.description') }}</p>
      <form class="login-form" @submit.prevent>
        <label class="field-label">
          <span>{{ t('login.emailLabel') }}</span>
          <input type="email" name="email" autocomplete="username" class="field-input" disabled />
        </label>
        <label class="field-label">
          <span>{{ t('login.passwordLabel') }}</span>
          <input
            type="password"
            name="password"
            autocomplete="current-password"
            class="field-input"
            disabled
          />
        </label>
        <button type="submit" class="submit-btn" disabled>
          {{ t('login.submitButton') }}
        </button>
      </form>
    </section>

    <section class="status-card" aria-live="polite">
      <div class="status-row">
        <span v-if="status === 'ready'" class="status-badge">
          <span aria-hidden="true">●</span> {{ t('app.skeletonReady') }}
        </span>
        <span v-else-if="status === 'error'" class="status-badge status-badge-alert">
          <span aria-hidden="true">▲</span> {{ t('app.skeletonOffline') }}
        </span>
        <span v-else class="status-badge">
          <span aria-hidden="true">◌</span> {{ t('app.skeletonLoading') }}
        </span>
      </div>

      <dl v-if="meta" class="meta-grid">
        <div class="meta-item">
          <dt>{{ t('app.productField') }}</dt>
          <dd>{{ meta.product_name }}</dd>
        </div>
        <div class="meta-item">
          <dt>{{ t('app.environmentField') }}</dt>
          <dd>{{ meta.environment }}</dd>
        </div>
        <div class="meta-item">
          <dt>{{ t('app.versionField') }}</dt>
          <dd>{{ meta.version }}</dd>
        </div>
        <div class="meta-item">
          <dt>{{ t('app.defaultLocaleField') }}</dt>
          <dd>{{ meta.default_locale }}</dd>
        </div>
      </dl>
    </section>
  </main>
</template>

<style scoped>
.qa-banner {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: center;
  gap: var(--space-3);
  background-color: var(--qa-banner-bg);
  color: var(--qa-banner-fg);
  padding: var(--qa-banner-padding-y) var(--qa-banner-padding-x);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
}

.qa-banner-label {
  font-weight: 700;
  letter-spacing: 0.05em;
}

.qa-banner-detail {
  font-family: var(--font-ui);
}

.shell {
  max-width: var(--shell-max-width);
  margin: 0 auto;
  padding: var(--shell-padding-y) var(--shell-padding-x);
}

.shell-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid var(--color-border-default);
  padding-bottom: var(--space-4);
  margin-bottom: var(--space-6);
}

.brand-title {
  margin: 0;
  font-family: var(--font-display);
  color: var(--color-text-accent);
  font-size: var(--font-size-2xl);
}

.brand-subtitle {
  margin: var(--space-1) 0 0;
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}

.locale-btn {
  font-family: var(--font-mono);
  font-size: var(--font-size-sm);
  background: var(--button-bg);
  border: 1px solid var(--button-border);
  color: var(--button-fg);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  cursor: pointer;
}

.locale-btn:hover {
  border-color: var(--button-hover-border);
}

.login-card {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
  margin-bottom: var(--space-6);
}

.login-heading {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-primary);
}

.login-desc {
  margin: 0 0 var(--space-4);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.login-form {
  display: grid;
  gap: var(--space-4);
}

.field-label {
  display: grid;
  gap: var(--space-1);
  font-size: var(--font-size-sm);
  font-weight: 500;
}

.field-input {
  font-family: var(--font-ui);
  font-size: var(--font-size-base);
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
}

.submit-btn {
  justify-self: start;
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 600;
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border: 1px solid var(--button-primary-bg);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  opacity: 0.65;
  cursor: not-allowed;
}

.status-card {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.status-row {
  display: flex;
  align-items: center;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  font-family: var(--font-mono);
  font-size: var(--font-size-sm);
  background: var(--badge-bg);
  color: var(--badge-fg);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  font-weight: 500;
}

.status-badge-alert {
  color: var(--badge-alert-fg);
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(var(--space-12), 1fr));
  gap: var(--space-4);
  margin: var(--space-6) 0 0;
  padding-top: var(--space-4);
  border-top: 1px solid var(--color-border-default);
}

.meta-item dt {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  margin-bottom: var(--space-1);
}

.meta-item dd {
  margin: 0;
  font-family: var(--font-mono);
  font-size: var(--font-size-base);
}
</style>
