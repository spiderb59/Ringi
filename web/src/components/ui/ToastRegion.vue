<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useToast } from '../../composables/useToast'

const { t } = useI18n()
const { toasts, dismiss } = useToast()
</script>

<template>
  <div class="toast-region" data-testid="toast-region">
    <div
      v-for="item in toasts"
      :key="item.id"
      class="toast-item"
      :class="item.kind === 'error' ? 'toast-error' : 'toast-success'"
      :role="item.kind === 'error' ? 'alert' : 'status'"
      :aria-live="item.kind === 'error' ? 'assertive' : 'polite'"
      :data-testid="item.kind === 'error' ? 'toast-error' : 'toast-success'"
    >
      <span class="toast-glyph" aria-hidden="true">{{ item.kind === 'error' ? '▲' : '●' }}</span>
      <span class="toast-message">{{ item.message }}</span>
      <button
        type="button"
        class="toast-dismiss"
        :aria-label="t('common.dismiss')"
        data-testid="toast-dismiss"
        @click="dismiss(item.id)"
      >
        ×
      </button>
    </div>
  </div>
</template>

<style scoped>
.toast-region {
  position: fixed;
  top: var(--space-4);
  right: var(--space-4);
  z-index: var(--z-toast);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  width: min(var(--toast-max-width), calc(100vw - var(--space-8)));
  pointer-events: none;
}

.toast-item {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  padding: var(--space-3) var(--space-4);
  border-radius: var(--radius-md);
  border: var(--table-border-line);
  background: var(--color-bg-surface);
  color: var(--color-text-primary);
  box-shadow: var(--shadow-elevated);
  font-size: var(--font-size-sm);
  pointer-events: auto;
}

.toast-success {
  border-left: var(--border-width-toast) solid var(--color-status-ok);
}

.toast-error {
  border-left: var(--border-width-toast) solid var(--color-status-alert);
}

.toast-glyph {
  flex-shrink: 0;
  line-height: 1.5;
}

.toast-success .toast-glyph {
  color: var(--color-status-ok);
}

.toast-error .toast-glyph {
  color: var(--color-status-alert);
}

.toast-message {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

.toast-dismiss {
  flex-shrink: 0;
  background: transparent;
  border: none;
  color: var(--color-text-muted);
  cursor: pointer;
  font-size: var(--font-size-lg);
  line-height: 1;
  padding: 0 var(--space-1);
}

.toast-dismiss:hover {
  color: var(--color-text-primary);
}

@media print {
  .toast-region {
    display: none;
  }
}
</style>
