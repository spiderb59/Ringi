<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { fetchSystemMeta, type MetaResponse } from './api/client'

const { t, locale } = useI18n()

const meta = ref<MetaResponse | null>(null)
const status = ref<'loading' | 'ready' | 'error'>('loading')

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
