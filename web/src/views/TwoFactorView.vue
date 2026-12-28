<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { postLoginLocation, sanitizeRedirect } from '../router/navigation'
import { ApiClientError, type AuthMethod } from '../api/client'
import { focusElement, useInitialFocus } from '../composables/useFocusManagement'
import { useRetryCooldown } from '../composables/useRetryCooldown'
import { WebAuthnCeremonyError, isWebAuthnSupported } from '../composables/useWebAuthn'
import { useAuthStore } from '../stores/auth'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const cooldown = useRetryCooldown()

const canOfferPasskey = computed(() => {
  const methods = auth.preAuth?.availableMethods ?? ['email_otp']
  return methods.includes('passkey')
})

const browserSupportsPasskey = ref<boolean>(isWebAuthnSupported())
const activeMode = ref<AuthMethod>('email_otp')
const otpCode = ref('')
const verifyingOtp = ref(false)
const resendingOtp = ref(false)
const verifyingPasskey = ref(false)
const errorKey = ref<string | null>(null)
const noticeKey = ref<string | null>(null)

const otpInputRef = ref<HTMLInputElement | null>(null)
const passkeyButtonRef = ref<HTMLButtonElement | null>(null)
const errorRegionRef = ref<HTMLDivElement | null>(null)

const isPending = computed(() => verifyingOtp.value || resendingOtp.value || verifyingPasskey.value)

useInitialFocus(otpInputRef)

function selectMode(mode: AuthMethod): void {
  if (isPending.value) {
    return
  }
  activeMode.value = mode
  errorKey.value = null
  noticeKey.value = null
  if (mode === 'email_otp') {
    focusElement(otpInputRef)
  } else {
    focusElement(passkeyButtonRef)
  }
}

async function handleVerifyOtp(): Promise<void> {
  errorKey.value = null
  noticeKey.value = null
  const trimmed = otpCode.value.trim()
  if (!/^\d{6}$/.test(trimmed)) {
    errorKey.value = 'twoFactor.invalidOtpFormat'
    focusElement(errorRegionRef)
    return
  }

  verifyingOtp.value = true
  try {
    await auth.completeEmailOtp(trimmed)
    otpCode.value = ''
    await router.push(postLoginLocation(route.query.redirect, auth.user))
  } catch (err) {
    if (err instanceof ApiClientError && err.status === 429) {
      if (err.retryAfterSeconds !== null) {
        cooldown.start(err.retryAfterSeconds)
        errorKey.value = 'twoFactor.rateLimitedSeconds'
      } else {
        errorKey.value = 'twoFactor.rateLimited'
      }
    } else {
      errorKey.value = 'twoFactor.invalidOrExpiredCode'
    }
    focusElement(errorRegionRef)
  } finally {
    verifyingOtp.value = false
  }
}

async function handleResendOtp(): Promise<void> {
  errorKey.value = null
  noticeKey.value = null
  resendingOtp.value = true
  try {
    await auth.resendOtp()
    noticeKey.value = 'twoFactor.otpResentNotice'
  } catch (err) {
    if (auth.phase === 'anonymous') {
      await router.push({ name: 'login' })
      return
    }
    if (err instanceof ApiClientError && err.status === 429) {
      if (err.retryAfterSeconds !== null) {
        cooldown.start(err.retryAfterSeconds)
        errorKey.value = 'twoFactor.rateLimitedSeconds'
      } else {
        errorKey.value = 'twoFactor.rateLimited'
      }
    } else {
      errorKey.value = 'twoFactor.challengeExpired'
    }
    focusElement(errorRegionRef)
  } finally {
    resendingOtp.value = false
  }
}

async function handlePasskeyVerify(): Promise<void> {
  errorKey.value = null
  noticeKey.value = null
  if (!browserSupportsPasskey.value) {
    errorKey.value = 'twoFactor.passkeyUnsupported'
    focusElement(errorRegionRef)
    return
  }

  verifyingPasskey.value = true
  try {
    await auth.completePasskeyLogin()
    await router.push(postLoginLocation(route.query.redirect, auth.user))
  } catch (err) {
    if (auth.phase === 'anonymous') {
      await router.push({ name: 'login' })
      return
    }
    if (err instanceof WebAuthnCeremonyError && err.kind === 'cancelled') {
      errorKey.value = 'twoFactor.passkeyCancelled'
    } else if (err instanceof WebAuthnCeremonyError && err.kind === 'unsupported') {
      errorKey.value = 'twoFactor.passkeyUnsupported'
    } else {
      errorKey.value = 'twoFactor.passkeyFailed'
    }
    focusElement(errorRegionRef)
  } finally {
    verifyingPasskey.value = false
  }
}

async function handleBackToLogin(): Promise<void> {
  auth.cancelPreAuth()
  const safeRedirect = sanitizeRedirect(route.query.redirect)
  await router.push(
    safeRedirect ? { name: 'login', query: { redirect: safeRedirect } } : { name: 'login' },
  )
}
</script>

<template>
  <section class="auth-card" data-testid="two-factor-view" aria-labelledby="two-factor-heading">
    <h2 id="two-factor-heading" class="card-heading">{{ t('twoFactor.heading') }}</h2>
    <p class="card-desc">{{ t('twoFactor.description') }}</p>

    <div
      v-if="canOfferPasskey"
      class="mode-switcher"
      role="group"
      :aria-label="t('twoFactor.modeTabLabel')"
    >
      <button
        type="button"
        class="mode-btn"
        :class="{ 'mode-btn-active': activeMode === 'email_otp' }"
        :aria-pressed="activeMode === 'email_otp'"
        :disabled="isPending"
        data-testid="mode-email-otp"
        @click="selectMode('email_otp')"
      >
        {{ t('twoFactor.emailTab') }}
      </button>
      <button
        type="button"
        class="mode-btn"
        :class="{ 'mode-btn-active': activeMode === 'passkey' }"
        :aria-pressed="activeMode === 'passkey'"
        :disabled="isPending"
        data-testid="mode-passkey"
        @click="selectMode('passkey')"
      >
        {{ t('twoFactor.passkeyTab') }}
      </button>
    </div>

    <div
      ref="errorRegionRef"
      class="alert-region"
      role="alert"
      aria-live="assertive"
      tabindex="-1"
      data-testid="two-factor-error"
    >
      <p v-if="errorKey" class="alert-error">
        {{
          errorKey === 'twoFactor.rateLimitedSeconds' && cooldown.isCoolingDown.value
            ? t(errorKey, { seconds: cooldown.remainingSeconds.value })
            : errorKey === 'twoFactor.rateLimitedSeconds'
              ? t('twoFactor.rateLimited')
              : t(errorKey)
        }}
      </p>
    </div>

    <div aria-live="polite" data-testid="two-factor-notice">
      <p v-if="noticeKey" class="alert-notice">{{ t(noticeKey) }}</p>
    </div>

    <form
      v-if="activeMode === 'email_otp'"
      class="stack-form"
      novalidate
      @submit.prevent="handleVerifyOtp"
    >
      <div class="field-group">
        <label for="two-factor-otp" class="field-label">{{ t('twoFactor.otpLabel') }}</label>
        <p id="two-factor-otp-hint" class="field-hint">{{ t('twoFactor.otpHint') }}</p>
        <input
          id="two-factor-otp"
          ref="otpInputRef"
          v-model="otpCode"
          type="text"
          name="code"
          inputmode="numeric"
          autocomplete="one-time-code"
          pattern="\d{6}"
          maxlength="6"
          aria-describedby="two-factor-otp-hint"
          :disabled="isPending"
          required
          class="field-input otp-input"
          data-testid="otp-input"
        />
      </div>

      <div class="form-actions">
        <button
          type="submit"
          class="primary-btn"
          :disabled="isPending || cooldown.isCoolingDown.value"
          data-testid="verify-otp-submit"
        >
          {{ verifyingOtp ? t('twoFactor.verifyingOtpButton') : t('twoFactor.verifyOtpButton') }}
        </button>
        <button
          type="button"
          class="secondary-btn"
          :disabled="isPending || cooldown.isCoolingDown.value"
          data-testid="resend-otp-button"
          @click="handleResendOtp"
        >
          {{ resendingOtp ? t('twoFactor.resendingOtpButton') : t('twoFactor.resendOtpButton') }}
        </button>
      </div>
    </form>

    <div v-else class="stack-form" data-testid="passkey-login-panel">
      <p class="field-hint">{{ t('twoFactor.passkeyDescription') }}</p>
      <p v-if="!browserSupportsPasskey" class="alert-error">
        {{ t('twoFactor.passkeyUnsupported') }}
      </p>
      <div class="form-actions">
        <button
          ref="passkeyButtonRef"
          type="button"
          class="primary-btn"
          :disabled="isPending || !browserSupportsPasskey"
          data-testid="passkey-verify-button"
          @click="handlePasskeyVerify"
        >
          {{
            verifyingPasskey
              ? t('twoFactor.verifyingPasskeyButton')
              : t('twoFactor.usePasskeyButton')
          }}
        </button>
      </div>
    </div>

    <div class="footer-actions">
      <button
        type="button"
        class="link-btn"
        :disabled="isPending"
        data-testid="back-to-login"
        @click="handleBackToLogin"
      >
        {{ t('twoFactor.backToLoginButton') }}
      </button>
    </div>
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

.mode-switcher {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  margin-bottom: var(--space-4);
}

.mode-btn {
  flex: 1;
  min-height: var(--size-control-min-h);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 500;
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
}

.mode-btn-active {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
  font-weight: 600;
}

.mode-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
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

.field-hint {
  margin: 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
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

.otp-input {
  font-family: var(--font-mono);
  font-size: var(--font-size-lg);
  letter-spacing: var(--tracking-otp);
}

.form-actions {
  display: flex;
  flex-wrap: wrap;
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

.secondary-btn {
  min-height: var(--size-control-min-h);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 500;
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  cursor: pointer;
}

.primary-btn:disabled,
.secondary-btn:disabled,
.link-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.footer-actions {
  margin-top: var(--space-6);
  padding-top: var(--space-4);
  border-top: var(--table-border-line);
}

.link-btn {
  background: transparent;
  border: none;
  padding: 0;
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  color: var(--color-text-accent);
  text-decoration: underline;
  cursor: pointer;
}
</style>
