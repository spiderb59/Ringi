<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { trapDialogTabKey } from '../../composables/useFocusManagement'
import { countTrimmedRunes } from '../../utils/waitTime'

export type DecisionAction = 'approve' | 'return' | 'reject' | 'withdraw'

const props = withDefaults(
  defineProps<{
    open: boolean
    action: DecisionAction
    title: string
    busy?: boolean
    minRunes?: number
  }>(),
  {
    busy: false,
    minRunes: 10,
  },
)

const emit = defineEmits<{
  confirm: [comment: string]
  cancel: []
}>()

const { t } = useI18n()
const comment = ref('')
const dialogRef = ref<HTMLElement | null>(null)
const textareaRef = ref<HTMLTextAreaElement | null>(null)
const error = ref('')
let previouslyFocused: HTMLElement | null = null

const requiresReason = computed(() => props.action !== 'approve')
const runeCount = computed(() => countTrimmedRunes(comment.value))
const meetsMinimum = computed(() => !requiresReason.value || runeCount.value >= props.minRunes)
const isDanger = computed(() => props.action === 'reject' || props.action === 'withdraw')

const heading = computed(() => t(`decisionModal.${props.action}Title`))
const confirmLabel = computed(() => t(`decisionModal.${props.action}Confirm`))
const labelText = computed(() => t(`decisionModal.${props.action}Label`))
const placeholderText = computed(() => t(`decisionModal.${props.action}Placeholder`))

function handleKeydown(event: KeyboardEvent): void {
  if (!props.open) return
  if (event.key === 'Escape' && !props.busy) {
    event.preventDefault()
    emit('cancel')
    return
  }
  trapDialogTabKey(dialogRef.value, event)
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
      comment.value = ''
      error.value = ''
      document.addEventListener('keydown', handleKeydown)
      await nextTick()
      textareaRef.value?.focus()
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

function submit(): void {
  const trimmed = comment.value.trim()
  if (requiresReason.value && countTrimmedRunes(trimmed) < props.minRunes) {
    error.value = t('decisionModal.minRunesError', { min: props.minRunes })
    return
  }
  error.value = ''
  emit('confirm', trimmed)
}
</script>

<template>
  <div
    v-if="open"
    class="modal-backdrop"
    data-testid="decision-modal-backdrop"
    @click.self="!busy && emit('cancel')"
  >
    <div
      ref="dialogRef"
      role="dialog"
      aria-modal="true"
      aria-labelledby="decision-modal-title"
      aria-describedby="decision-modal-subtitle"
      class="modal-card"
      data-testid="decision-modal"
    >
      <h2 id="decision-modal-title" class="modal-title">{{ heading }}</h2>
      <p id="decision-modal-subtitle" class="modal-subtitle">{{ title }}</p>

      <form @submit.prevent="submit">
        <div class="field-group">
          <label for="decision-comment" class="field-label">
            {{ labelText }}
            <span v-if="requiresReason" class="required-mark" aria-hidden="true">*</span>
          </label>
          <textarea
            id="decision-comment"
            ref="textareaRef"
            v-model="comment"
            rows="4"
            class="field-textarea"
            :placeholder="placeholderText"
            data-testid="decision-comment-input"
          />
          <div class="field-meta">
            <span
              class="rune-counter"
              :class="{ 'rune-counter-warn': requiresReason && !meetsMinimum }"
              data-testid="decision-rune-count"
            >
              {{
                requiresReason
                  ? t('decisionModal.runeCountRequired', { count: runeCount, min: minRunes })
                  : t('decisionModal.runeCountOptional', { count: runeCount })
              }}
            </span>
          </div>
          <p v-if="error" class="field-error" role="alert" aria-live="assertive">
            {{ error }}
          </p>
        </div>

        <div class="modal-actions">
          <button
            type="button"
            class="btn"
            :disabled="busy"
            data-testid="decision-cancel-btn"
            @click="emit('cancel')"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="submit"
            class="btn"
            :class="isDanger ? 'btn-danger' : 'btn-primary'"
            :disabled="busy || !meetsMinimum"
            data-testid="decision-confirm-btn"
          >
            {{ confirmLabel }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-4);
  background: var(--color-bg-overlay);
}

.modal-card {
  width: 100%;
  max-width: var(--size-auth-card);
  padding: var(--card-padding);
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  box-shadow: var(--shadow-elevated);
}

.modal-title {
  margin: 0 0 var(--space-1);
  font-family: var(--font-display);
  font-size: var(--font-size-lg);
  color: var(--color-text-accent);
}

.modal-subtitle {
  margin: 0 0 var(--space-4);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.field-label {
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.required-mark {
  color: var(--color-status-alert);
  margin-left: var(--space-1);
}

.field-textarea {
  width: 100%;
  padding: var(--input-padding-y) var(--input-padding-x);
  background: var(--input-bg);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
  resize: vertical;
}

.field-meta {
  display: flex;
  justify-content: flex-end;
}

.rune-counter {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.rune-counter-warn {
  color: var(--color-status-alert);
}

.field-error {
  margin: 0;
  font-size: var(--font-size-xs);
  color: var(--color-status-alert);
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-2);
  margin-top: var(--space-6);
}

.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-danger {
  background: var(--color-status-alert);
  border-color: var(--color-border-alert);
  color: var(--color-text-on-accent);
}
</style>
