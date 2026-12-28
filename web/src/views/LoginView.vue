<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ApiClientError } from '../api/client'
import { focusElement, useInitialFocus } from '../composables/useFocusManagement'
import { useRetryCooldown } from '../composables/useRetryCooldown'
import { sanitizeRedirect } from '../router/navigation'
import { useAuthStore } from '../stores/auth'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const cooldown = useRetryCooldown()

const email = ref('')
const password = ref('')
const submitting = ref(false)
const rateLimited = ref(false)
const errorKey = ref<string | null>(null)

const emailInputRef = ref<HTMLInputElement | null>(null)
const errorRegionRef = ref<HTMLDivElement | null>(null)

useInitialFocus(emailInputRef)

async function handleSubmit(): Promise<void> {
  errorKey.value = null
  const trimmedEmail = email.value.trim()
  if (!trimmedEmail || password.value.length === 0) {
    errorKey.value = 'login.validationRequired'
    focusElement(errorRegionRef)
    return
  }

  submitting.value = true
  try {
    await auth.startLogin(trimmedEmail, password.value)
    password.value = ''
    const safeRedirect = sanitizeRedirect(route.query.redirect)
    await router.push(
      safeRedirect
        ? { name: 'two-factor', query: { redirect: safeRedirect } }
        : { name: 'two-factor' },
    )
  } catch (err) {
    if (err instanceof ApiClientError && err.status === 429) {
      if (err.retryAfterSeconds !== null) {
        cooldown.start(err.retryAfterSeconds)
        errorKey.value = 'login.rateLimitedSeconds'
        rateLimited.value = false
      } else {
        errorKey.value = 'login.rateLimited'
        rateLimited.value = true
      }
    } else if (err instanceof ApiClientError && (err.status === 401 || err.status === 422)) {
      errorKey.value = 'login.invalidCredentials'
    } else {
      errorKey.value = 'login.genericError'
    }
    focusElement(errorRegionRef)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <section class="auth-card" data-testid="login-shell" aria-labelledby="login-heading">
    <h2 id="login-heading" class="card-heading">{{ t('login.heading') }}</h2>
    <p class="card-desc">{{ t('login.description') }}</p>

    <div
      ref="errorRegionRef"
      class="alert-region"
      role="alert"
      aria-live="assertive"
      tabindex="-1"
      data-testid="login-error"
    >
      <p v-if="errorKey" class="alert-error">
        {{
          errorKey === 'login.rateLimitedSeconds' && cooldown.isCoolingDown.value
            ? t(errorKey, { seconds: cooldown.remainingSeconds.value })
            : errorKey === 'login.rateLimitedSeconds'
              ? t('login.rateLimited')
              : t(errorKey)
        }}
      </p>
    </div>

    <form class="stack-form" novalidate @submit.prevent="handleSubmit">
      <div class="field-group">
        <label for="login-email" class="field-label">{{ t('login.emailLabel') }}</label>
        <input
          id="login-email"
          ref="emailInputRef"
          v-model="email"
          type="email"
          name="email"
          autocomplete="username"
          :placeholder="t('login.emailPlaceholder')"
          :disabled="submitting"
          required
          class="field-input"
        />
      </div>

      <div class="field-group">
        <label for="login-password" class="field-label">{{ t('login.passwordLabel') }}</label>
        <input
          id="login-password"
          v-model="password"
          type="password"
          name="password"
          autocomplete="current-password"
          maxlength="256"
          :disabled="submitting"
          required
          class="field-input"
        />
      </div>

      <div class="form-actions">
        <button
          type="submit"
          class="primary-btn"
          :disabled="submitting || rateLimited || cooldown.isCoolingDown.value"
          data-testid="login-submit"
        >
          {{ submitting ? t('login.submittingButton') : t('login.submitButton') }}
        </button>
      </div>
    </form>
  </section>
</template>

<style scoped>
.auth-card {
  max-width: var(--size-auth-card);
  margin: 0 auto var(--space-6);
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.card-heading {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-primary);
}

.card-desc {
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

.stack-form {
  display: grid;
  gap: var(--space-4);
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

.field-input:disabled {
  background: var(--color-bg-subtle);
  color: var(--color-text-muted);
}

.form-actions {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.primary-btn {
  min-height: var(--size-control-min-h);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 600;
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border: var(--border-width-thin) solid var(--button-primary-bg);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  cursor: pointer;
}

.primary-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
