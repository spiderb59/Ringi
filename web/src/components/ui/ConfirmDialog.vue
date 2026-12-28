<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    message: string
    confirmLabel?: string
    cancelLabel?: string
    tone?: 'danger' | 'default'
    busy?: boolean
    confirmTestId?: string
    cancelTestId?: string
  }>(),
  {
    confirmLabel: '',
    cancelLabel: '',
    tone: 'default',
    busy: false,
    confirmTestId: 'confirm-dialog-confirm',
    cancelTestId: 'confirm-dialog-cancel',
  },
)

const emit = defineEmits<{
  confirm: []
  cancel: []
}>()

const { t } = useI18n()
const dialogRef = ref<HTMLElement | null>(null)
const cancelBtnRef = ref<HTMLButtonElement | null>(null)
const confirmBtnRef = ref<HTMLButtonElement | null>(null)
let previouslyFocused: HTMLElement | null = null

const titleId = 'confirm-dialog-title'
const descriptionId = 'confirm-dialog-description'

function getFocusableElements(): HTMLElement[] {
  if (!dialogRef.value) return []
  return Array.from(
    dialogRef.value.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  )
}

function handleKeydown(event: KeyboardEvent): void {
  if (!props.open) return
  if (event.key === 'Escape') {
    event.preventDefault()
    if (!props.busy) emit('cancel')
    return
  }
  if (event.key !== 'Tab') return
  const focusable = getFocusableElements()
  if (focusable.length === 0) return
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}

function restoreFocus(): void {
  previouslyFocused?.focus()
  previouslyFocused = null
}

watch(
  () => props.open,
  async (isOpen) => {
    if (isOpen) {
      previouslyFocused =
        document.activeElement instanceof HTMLElement ? document.activeElement : null
      document.addEventListener('keydown', handleKeydown)
      await nextTick()
      if (props.tone === 'danger') {
        cancelBtnRef.value?.focus()
      } else {
        confirmBtnRef.value?.focus()
      }
    } else {
      document.removeEventListener('keydown', handleKeydown)
      await nextTick()
      restoreFocus()
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <div
    v-if="open"
    class="dialog-backdrop"
    data-testid="confirm-dialog-backdrop"
    @click.self="!busy && emit('cancel')"
  >
    <div
      ref="dialogRef"
      class="dialog-panel"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="titleId"
      :aria-describedby="descriptionId"
      data-testid="confirm-dialog"
    >
      <h2 :id="titleId" class="dialog-title">{{ title }}</h2>
      <p :id="descriptionId" class="dialog-message">{{ message }}</p>
      <div class="dialog-actions">
        <button
          ref="cancelBtnRef"
          type="button"
          class="btn-secondary"
          :disabled="busy"
          :data-testid="cancelTestId"
          @click="emit('cancel')"
        >
          {{ cancelLabel || t('common.cancel') }}
        </button>
        <button
          ref="confirmBtnRef"
          type="button"
          class="btn-confirm"
          :class="tone === 'danger' ? 'btn-danger' : 'btn-primary'"
          :disabled="busy"
          :data-testid="confirmTestId"
          @click="emit('confirm')"
        >
          {{ confirmLabel || t('common.confirm') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dialog-backdrop {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-4);
  background: var(--color-bg-overlay);
}

.dialog-panel {
  width: min(var(--dialog-max-width), 100%);
  background: var(--color-bg-surface);
  border: var(--table-border-line);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-elevated);
  padding: var(--space-6);
}

.dialog-title {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--font-size-lg);
  color: var(--color-text-primary);
}

.dialog-message {
  margin: 0 0 var(--space-6);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
}

.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
}

.btn-secondary,
.btn-confirm {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-secondary {
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
}

.btn-secondary:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}

.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border: var(--border-width-thin) solid var(--button-primary-bg);
}

.btn-danger {
  background: var(--color-status-alert);
  color: var(--color-text-on-accent);
  border: var(--border-width-thin) solid var(--color-status-alert);
}

.btn-secondary:disabled,
.btn-confirm:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
