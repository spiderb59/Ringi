<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MetaResponse } from '../../api/client'

const props = defineProps<{
  meta: MetaResponse | null
  status: 'loading' | 'ready' | 'error'
  localeCode: string
}>()

const emit = defineEmits<{
  toggleLocale: []
}>()

const { t } = useI18n()

const statusText = computed(() => {
  if (props.status === 'ready') return t('app.skeletonReady')
  if (props.status === 'error') return t('app.skeletonOffline')
  return t('app.skeletonLoading')
})

const statusDetail = computed(() => {
  if (!props.meta) return ''
  return `${props.meta.environment} · v${props.meta.version}`
})
</script>

<template>
  <main class="auth-shell" data-testid="auth-shell">
    <header class="auth-header">
      <div>
        <h1 class="brand-title">{{ t('app.name') }}</h1>
        <p class="brand-subtitle">{{ t('app.subtitle') }}</p>
      </div>
      <button
        type="button"
        class="locale-btn"
        data-testid="locale-toggle"
        @click="emit('toggleLocale')"
      >
        {{ t('app.localeLabel') }}: {{ localeCode }}
      </button>
    </header>

    <div class="auth-content">
      <slot />
    </div>

    <p
      class="status-line"
      :class="{ 'status-line-alert': status === 'error' }"
      aria-live="polite"
      data-testid="auth-status-line"
    >
      <span aria-hidden="true">{{ status === 'error' ? '▲' : '●' }}</span>
      {{ statusText }}<span v-if="statusDetail"> · {{ statusDetail }}</span>
    </p>
  </main>
</template>

<style scoped>
.auth-shell {
  max-width: var(--size-auth-card);
  margin: 0 auto;
  padding: var(--space-8) var(--space-4);
}

.auth-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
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
  min-height: var(--size-control-min-h);
  font-size: var(--font-size-xs);
  font-family: var(--font-mono);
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

.status-line {
  margin: var(--space-6) 0 0;
  text-align: center;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--color-status-ok);
}

.status-line-alert {
  color: var(--color-status-alert);
}
</style>
