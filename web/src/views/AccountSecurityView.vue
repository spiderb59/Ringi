<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DepartmentTier } from '../api/client'
import { useAccountSecurity } from '../composables/useAccountSecurity'
import { focusElement, useInitialFocus } from '../composables/useFocusManagement'
import { useAuthStore } from '../stores/auth'

const { t, locale } = useI18n()
const auth = useAuthStore()
const sec = useAccountSecurity()

const headingRef = ref<HTMLHeadingElement | null>(null)
const passkeyErrorRef = ref<HTMLDivElement | null>(null)
const passwordErrorRef = ref<HTMLDivElement | null>(null)

useInitialFocus(headingRef)

onMounted(() => {
  void sec.loadPasskeys()
})

const displayName = computed(() => {
  if (!auth.user) {
    return ''
  }
  return locale.value === 'ja' ? auth.user.display_name_ja : auth.user.display_name_en
})

const departmentName = computed(() => {
  if (!auth.user) {
    return ''
  }
  const localized =
    locale.value === 'ja' ? auth.user.department_name_ja : auth.user.department_name_en
  return `${localized} (${auth.user.department_code})`
})

function formatTier(tier: DepartmentTier): string {
  if (tier === 'department_head') {
    return t('security.tierDepartmentHead')
  }
  if (tier === 'manager') {
    return t('security.tierManager')
  }
  return t('security.tierEmployee')
}

function formatTimestamp(iso: string | null | undefined): string {
  if (!iso) {
    return t('security.neverUsed')
  }
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime())) {
    return iso
  }
  return parsed.toLocaleString(locale.value === 'ja' ? 'ja-JP' : 'en-US')
}

async function onRegisterPasskey(): Promise<void> {
  const ok = await sec.registerPasskey()
  if (!ok) {
    focusElement(passkeyErrorRef)
  }
}

async function onSaveRename(passkeyId: string): Promise<void> {
  const ok = await sec.saveRename(passkeyId)
  if (!ok) {
    focusElement(passkeyErrorRef)
  }
}

async function onConfirmDelete(passkeyId: string): Promise<void> {
  const ok = await sec.confirmDelete(passkeyId)
  if (!ok) {
    focusElement(passkeyErrorRef)
  }
}

async function onUpdatePassword(): Promise<void> {
  const ok = await sec.submitPasswordChange()
  if (!ok) {
    focusElement(passwordErrorRef)
  }
}
</script>

<template>
  <div class="security-page" data-testid="account-security-view">
    <h2 ref="headingRef" tabindex="-1" class="page-heading">{{ t('security.heading') }}</h2>

    <section v-if="auth.user" class="panel-card" aria-labelledby="profile-heading">
      <h3 id="profile-heading" class="section-heading">{{ t('security.profileHeading') }}</h3>
      <p class="profile-identity">
        <strong>{{ displayName }}</strong>
        <span class="mono-text">{{ auth.user.email }}</span>
      </p>
      <dl class="profile-grid">
        <div class="profile-item">
          <dt>{{ t('security.departmentField') }}</dt>
          <dd>{{ departmentName }}</dd>
        </div>
        <div class="profile-item">
          <dt>{{ t('security.tierField') }}</dt>
          <dd>{{ formatTier(auth.user.department_tier) }}</dd>
        </div>
        <div class="profile-item">
          <dt>{{ t('security.authMethodField') }}</dt>
          <dd>
            {{
              auth.user.auth_method === 'passkey'
                ? t('security.methodPasskey')
                : t('security.methodEmailOtp')
            }}
          </dd>
        </div>
        <div class="profile-item">
          <dt>{{ t('security.rolesField') }}</dt>
          <dd>
            <span v-if="auth.user.roles.length === 0" class="muted-text">
              {{ t('security.noRoles') }}
            </span>
            <span v-for="role in auth.user.roles" :key="role" class="chip-badge">
              {{ role }}
            </span>
          </dd>
        </div>
      </dl>
    </section>

    <section class="panel-card" aria-labelledby="passkeys-heading">
      <h3 id="passkeys-heading" class="section-heading">{{ t('security.passkeysHeading') }}</h3>
      <p class="section-desc">{{ t('security.passkeysDescription') }}</p>

      <div
        ref="passkeyErrorRef"
        class="alert-region"
        role="alert"
        aria-live="assertive"
        tabindex="-1"
        data-testid="passkey-error"
      >
        <p v-if="sec.passkeyErrorKey.value" class="alert-error">
          {{ t(sec.passkeyErrorKey.value) }}
        </p>
      </div>

      <div aria-live="polite" data-testid="passkey-notice">
        <p v-if="sec.passkeyNoticeKey.value" class="alert-notice">
          {{ t(sec.passkeyNoticeKey.value) }}
        </p>
      </div>

      <form class="inline-form" novalidate @submit.prevent="onRegisterPasskey">
        <div class="field-group grow-field">
          <label for="new-passkey-label" class="field-label">
            {{ t('security.newPasskeyLabel') }}
          </label>
          <input
            id="new-passkey-label"
            v-model="sec.newLabel.value"
            type="text"
            maxlength="100"
            :placeholder="t('security.newPasskeyPlaceholder')"
            :disabled="sec.registering.value || !sec.passkeySupported.value"
            class="field-input"
            data-testid="new-passkey-label"
          />
        </div>
        <button
          type="submit"
          class="primary-btn align-end"
          :disabled="sec.registering.value || !sec.passkeySupported.value"
          data-testid="register-passkey-button"
        >
          {{
            sec.registering.value
              ? t('security.registeringPasskeyButton')
              : t('security.registerPasskeyButton')
          }}
        </button>
      </form>

      <p v-if="!sec.passkeySupported.value" class="muted-text" data-testid="passkey-unsupported">
        {{ t('security.passkeyUnsupported') }}
      </p>

      <div v-if="sec.listStatus.value === 'loading'" class="state-box" aria-live="polite">
        {{ t('security.passkeysLoading') }}
      </div>

      <div
        v-else-if="sec.listStatus.value === 'error'"
        class="state-box state-box-error"
        role="alert"
      >
        <span>{{ t('security.passkeysLoadError') }}</span>
        <button
          type="button"
          class="secondary-btn"
          data-testid="retry-passkeys"
          @click="sec.loadPasskeys()"
        >
          {{ t('security.retryButton') }}
        </button>
      </div>

      <p
        v-else-if="sec.passkeys.value.length === 0"
        class="state-box"
        data-testid="passkeys-empty"
      >
        {{ t('security.passkeysEmpty') }}
      </p>

      <ul v-else class="passkey-list" data-testid="passkey-list">
        <li v-for="item in sec.passkeys.value" :key="item.id" class="passkey-row">
          <div class="passkey-main">
            <div v-if="sec.editingId.value === item.id" class="rename-row">
              <label :for="`rename-${item.id}`" class="field-label">
                {{ t('security.renameInputLabel') }}
              </label>
              <div class="action-cluster">
                <input
                  :id="`rename-${item.id}`"
                  v-model="sec.editingLabel.value"
                  type="text"
                  maxlength="100"
                  :disabled="sec.savingRenameId.value === item.id"
                  class="field-input"
                  data-testid="rename-passkey-input"
                />
                <button
                  type="button"
                  class="primary-btn"
                  :disabled="sec.savingRenameId.value === item.id"
                  data-testid="save-rename-button"
                  @click="onSaveRename(item.id)"
                >
                  {{
                    sec.savingRenameId.value === item.id
                      ? t('security.savingRenameButton')
                      : t('security.saveRenameButton')
                  }}
                </button>
                <button
                  type="button"
                  class="secondary-btn"
                  :disabled="sec.savingRenameId.value === item.id"
                  @click="sec.cancelRename()"
                >
                  {{ t('security.cancelButton') }}
                </button>
              </div>
            </div>

            <template v-else>
              <div class="passkey-title-row">
                <strong class="passkey-label">{{ item.label }}</strong>
                <span class="chip-badge">
                  {{
                    item.backup_eligible
                      ? t('security.syncedBadge')
                      : t('security.deviceBoundBadge')
                  }}
                </span>
              </div>
              <p class="passkey-meta">
                <span>
                  {{ t('security.createdAtLabel') }}: {{ formatTimestamp(item.created_at) }}
                </span>
                <span>
                  {{ t('security.lastUsedAtLabel') }}: {{ formatTimestamp(item.last_used_at) }}
                </span>
              </p>
            </template>
          </div>

          <div v-if="sec.editingId.value !== item.id" class="action-cluster">
            <template v-if="sec.confirmingDeleteId.value === item.id">
              <button
                type="button"
                class="danger-btn"
                :disabled="sec.deletingId.value === item.id"
                data-testid="confirm-delete-passkey"
                @click="onConfirmDelete(item.id)"
              >
                {{
                  sec.deletingId.value === item.id
                    ? t('security.deletingButton')
                    : t('security.confirmDeleteButton')
                }}
              </button>
              <button
                type="button"
                class="secondary-btn"
                :disabled="sec.deletingId.value === item.id"
                @click="sec.cancelDelete()"
              >
                {{ t('security.cancelButton') }}
              </button>
            </template>
            <template v-else>
              <button
                type="button"
                class="secondary-btn"
                data-testid="rename-passkey-button"
                @click="sec.beginRename(item)"
              >
                {{ t('security.renameButton') }}
              </button>
              <button
                type="button"
                class="danger-btn"
                data-testid="delete-passkey-button"
                @click="sec.requestDelete(item.id)"
              >
                {{ t('security.deleteButton') }}
              </button>
            </template>
          </div>
        </li>
      </ul>
    </section>

    <section class="panel-card" aria-labelledby="password-heading">
      <h3 id="password-heading" class="section-heading">{{ t('security.passwordHeading') }}</h3>
      <p class="section-desc">{{ t('security.passwordDescription') }}</p>

      <div
        ref="passwordErrorRef"
        class="alert-region"
        role="alert"
        aria-live="assertive"
        tabindex="-1"
        data-testid="password-error"
      >
        <p v-if="sec.passwordErrorKey.value" class="alert-error">
          {{
            sec.passwordErrorKey.value === 'security.passwordRateLimitedSeconds' &&
            sec.passwordCooldown.isCoolingDown.value
              ? t(sec.passwordErrorKey.value, {
                  seconds: sec.passwordCooldown.remainingSeconds.value,
                })
              : sec.passwordErrorKey.value === 'security.passwordRateLimitedSeconds'
                ? t('security.passwordRateLimited')
                : t(sec.passwordErrorKey.value)
          }}
        </p>
      </div>

      <div aria-live="polite" data-testid="password-notice">
        <p v-if="sec.passwordNoticeKey.value" class="alert-notice">
          {{ t(sec.passwordNoticeKey.value) }}
        </p>
      </div>

      <form class="stack-form" novalidate @submit.prevent="onUpdatePassword">
        <div class="field-group">
          <label for="current-password" class="field-label">
            {{ t('security.currentPasswordLabel') }}
          </label>
          <input
            id="current-password"
            v-model="sec.currentPassword.value"
            type="password"
            autocomplete="current-password"
            maxlength="256"
            :disabled="sec.updatingPassword.value"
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
            v-model="sec.newPassword.value"
            type="password"
            autocomplete="new-password"
            minlength="12"
            maxlength="256"
            :disabled="sec.updatingPassword.value"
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
            v-model="sec.confirmPassword.value"
            type="password"
            autocomplete="new-password"
            minlength="12"
            maxlength="256"
            :disabled="sec.updatingPassword.value"
            required
            class="field-input"
          />
        </div>

        <div>
          <button
            type="submit"
            class="primary-btn"
            :disabled="sec.updatingPassword.value || sec.passwordCooldown.isCoolingDown.value"
            data-testid="update-password-button"
          >
            {{
              sec.updatingPassword.value
                ? t('security.updatingPasswordButton')
                : t('security.updatePasswordButton')
            }}
          </button>
        </div>
      </form>
    </section>
  </div>
</template>

<style scoped>
.security-page {
  display: grid;
  gap: var(--space-6);
  margin-bottom: var(--space-6);
}

.page-heading {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-primary);
}

.page-heading:focus {
  outline: none;
}

.panel-card {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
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

.profile-identity {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--space-3);
  margin: 0 0 var(--space-4);
}

.mono-text {
  font-family: var(--font-mono);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.muted-text {
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.profile-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(var(--space-12), 1fr));
  gap: var(--space-4);
  margin: 0;
  padding-top: var(--space-4);
  border-top: 1px solid var(--color-border-default);
}

.profile-item dt {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  margin-bottom: var(--space-1);
}

.profile-item dd {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-1);
  font-size: var(--font-size-sm);
}

.chip-badge {
  display: inline-flex;
  align-items: center;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  background: var(--badge-bg);
  color: var(--badge-fg);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
}

.alert-region:focus {
  outline: none;
}

.alert-error {
  margin: 0 0 var(--space-4);
  padding: var(--space-2) var(--space-3);
  border: 1px solid var(--color-border-alert);
  border-radius: var(--radius-sm);
  background: var(--color-bg-subtle);
  color: var(--color-status-alert);
  font-size: var(--font-size-sm);
  font-weight: 500;
}

.alert-notice {
  margin: 0 0 var(--space-4);
  padding: var(--space-2) var(--space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-sm);
  font-weight: 500;
}

.inline-form {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  margin-bottom: var(--space-4);
}

.grow-field {
  flex: 1;
}

.align-end {
  align-self: flex-end;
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
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
}

.state-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  margin: 0;
  padding: var(--space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.state-box-error {
  border-color: var(--color-border-alert);
  color: var(--color-status-alert);
}

.passkey-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: var(--space-3);
}

.passkey-row {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
}

.passkey-main {
  flex: 1;
}

.passkey-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
  margin-bottom: var(--space-1);
}

.passkey-label {
  font-size: var(--font-size-base);
}

.passkey-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-4);
  margin: 0;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.rename-row {
  display: grid;
  gap: var(--space-1);
}

.action-cluster {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
}

.primary-btn,
.secondary-btn,
.danger-btn {
  min-height: var(--size-control-min-h);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  cursor: pointer;
}

.primary-btn {
  font-weight: 600;
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border: 1px solid var(--button-primary-bg);
}

.secondary-btn {
  font-weight: 500;
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
}

.danger-btn {
  font-weight: 600;
  background: var(--button-bg);
  color: var(--color-status-alert);
  border: 1px solid var(--color-border-alert);
}

.primary-btn:disabled,
.secondary-btn:disabled,
.danger-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
