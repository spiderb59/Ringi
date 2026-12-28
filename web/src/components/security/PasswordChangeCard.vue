<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { focusElement } from '../../composables/useFocusManagement'

defineProps<{
  updating: boolean
  isCoolingDown: boolean
  remainingSeconds: number
  errorKey: string | null
  noticeKey: string | null
}>()

const currentPassword = defineModel<string>('currentPassword', { required: true })
const newPassword = defineModel<string>('newPassword', { required: true })
const confirmPassword = defineModel<string>('confirmPassword', { required: true })

const emit = defineEmits<{
  submit: []
}>()

const { t } = useI18n()
const errorRef = ref<HTMLDivElement | null>(null)

function focusError(): void {
  focusElement(errorRef)
}

defineExpose({ focusError })
</script>

<template>
  <section class="panel-card" aria-labelledby="password-heading">
    <h3 id="password-heading" class="section-heading">{{ t('security.passwordHeading') }}</h3>
    <p class="section-desc">{{ t('security.passwordDescription') }}</p>

    <div
      ref="errorRef"
      class="alert-region"
      role="alert"
      aria-live="assertive"
      tabindex="-1"
      data-testid="password-error"
    >
      <p v-if="errorKey" class="alert-error">
        {{
          errorKey === 'security.passwordRateLimitedSeconds' && isCoolingDown
            ? t(errorKey, { seconds: remainingSeconds })
            : errorKey === 'security.passwordRateLimitedSeconds'
              ? t('security.passwordRateLimited')
              : t(errorKey)
        }}
      </p>
    </div>

    <div aria-live="polite" data-testid="password-notice">
      <p v-if="noticeKey" class="alert-notice">
        {{ t(noticeKey) }}
      </p>
    </div>

    <form class="stack-form" novalidate @submit.prevent="emit('submit')">
      <div class="field-group">
        <label for="current-password" class="field-label">
          {{ t('security.currentPasswordLabel') }}
        </label>
        <input
          id="current-password"
          v-model="currentPassword"
          type="password"
          autocomplete="current-password"
          maxlength="256"
          :disabled="updating"
          required
          class="field-input"
        />
      </div>

      <div class="field-group">
        <label for="new-password" class="field-label">
          {{ t('security.newPasswordLabel') }}
        </label>
        <input
          id="new-password"
          v-model="newPassword"
          type="password"
          autocomplete="new-password"
          minlength="12"
          maxlength="256"
          :disabled="updating"
          required
          class="field-input"
        />
      </div>

      <div class="field-group">
        <label for="confirm-password" class="field-label">
          {{ t('security.confirmPasswordLabel') }}
        </label>
        <input
          id="confirm-password"
          v-model="confirmPassword"
          type="password"
          autocomplete="new-password"
          minlength="12"
          maxlength="256"
          :disabled="updating"
          required
          class="field-input"
        />
      </div>

      <div>
        <button
          type="submit"
          class="primary-btn"
          :disabled="updating || isCoolingDown"
          data-testid="update-password-button"
        >
          {{ updating ? t('security.updatingPasswordButton') : t('security.updatePasswordButton') }}
        </button>
      </div>
    </form>
  </section>
</template>

<style scoped>
.panel-card {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.section-heading {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--font-size-lg);
  color: var(--color-text-primary);
}

.section-desc {
  margin: 0 0 var(--space-4);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.alert-region:focus {
  outline: none;
}

.alert-error {
  margin: 0 0 var(--space-4);
  padding: var(--space-2) var(--space-3);
  border: var(--border-width-thin) solid var(--color-border-alert);
  border-radius: var(--radius-sm);
  background: var(--color-bg-subtle);
  color: var(--color-status-alert);
  font-size: var(--font-size-sm);
  font-weight: 500;
}

.alert-notice {
  margin: 0 0 var(--space-4);
  padding: var(--space-2) var(--space-3);
  border: var(--table-border-line);
  border-radius: var(--radius-sm);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-sm);
  font-weight: 500;
}

.stack-form {
  display: grid;
  gap: var(--space-4);
  max-width: var(--size-auth-card);
}

.field-group {
  display: grid;
  gap: var(--space-1);
}

.field-label {
  font-size: var(--font-size-sm);
  font-weight: 500;
  color: var(--color-text-primary);
}

.field-input {
  min-height: var(--size-control-min-h);
  font-family: var(--font-ui);
  font-size: var(--font-size-base);
  background: var(--input-bg);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
}

.primary-btn {
  min-height: var(--size-control-min-h);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 600;
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border: var(--border-width-thin) solid var(--button-primary-bg);
  cursor: pointer;
}

.primary-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
