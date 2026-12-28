<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PasskeyItem } from '../../api/client'
import { focusElement } from '../../composables/useFocusManagement'
import { useFormatters } from '../../composables/useFormatters'

defineProps<{
  passkeys: readonly PasskeyItem[]
  listStatus: 'idle' | 'loading' | 'ready' | 'error'
  passkeySupported: boolean
  registering: boolean
  savingRenameId: string | null
  confirmingDeleteId: string | null
  deletingId: string | null
  editingId: string | null
  errorKey: string | null
  noticeKey: string | null
}>()

const newLabel = defineModel<string>('newLabel', { required: true })
const editingLabel = defineModel<string>('editingLabel', { required: true })

const emit = defineEmits<{
  reload: []
  register: []
  beginRename: [item: PasskeyItem]
  saveRename: [id: string]
  cancelRename: []
  requestDelete: [id: string]
  confirmDelete: [id: string]
  cancelDelete: []
}>()

const { t } = useI18n()
const { dateTime } = useFormatters()
const errorRef = ref<HTMLDivElement | null>(null)

function focusError(): void {
  focusElement(errorRef)
}

defineExpose({ focusError })

function formatTimestamp(iso: string | null | undefined): string {
  return dateTime(iso, t('security.neverUsed'))
}
</script>

<template>
  <section class="panel-card" aria-labelledby="passkeys-heading">
    <h3 id="passkeys-heading" class="section-heading">{{ t('security.passkeysHeading') }}</h3>
    <p class="section-desc">{{ t('security.passkeysDescription') }}</p>

    <div
      ref="errorRef"
      class="alert-region"
      role="alert"
      aria-live="assertive"
      tabindex="-1"
      data-testid="passkey-error"
    >
      <p v-if="errorKey" class="alert-error">
        {{ t(errorKey) }}
      </p>
    </div>

    <div aria-live="polite" data-testid="passkey-notice">
      <p v-if="noticeKey" class="alert-notice">
        {{ t(noticeKey) }}
      </p>
    </div>

    <form class="inline-form" novalidate @submit.prevent="emit('register')">
      <div class="field-group grow-field">
        <label for="new-passkey-label" class="field-label">
          {{ t('security.newPasskeyLabel') }}
        </label>
        <input
          id="new-passkey-label"
          v-model="newLabel"
          type="text"
          maxlength="100"
          :placeholder="t('security.newPasskeyPlaceholder')"
          :disabled="registering || !passkeySupported"
          class="field-input"
          data-testid="new-passkey-label"
        />
      </div>
      <button
        type="submit"
        class="primary-btn align-end"
        :disabled="registering || !passkeySupported"
        data-testid="register-passkey-button"
      >
        {{
          registering ? t('security.registeringPasskeyButton') : t('security.registerPasskeyButton')
        }}
      </button>
    </form>

    <p v-if="!passkeySupported" class="muted-text" data-testid="passkey-unsupported">
      {{ t('security.passkeyUnsupported') }}
    </p>

    <div v-if="listStatus === 'loading'" class="state-box" aria-live="polite">
      {{ t('security.passkeysLoading') }}
    </div>

    <div v-else-if="listStatus === 'error'" class="state-box state-box-error" role="alert">
      <span>{{ t('security.passkeysLoadError') }}</span>
      <button
        type="button"
        class="secondary-btn"
        data-testid="retry-passkeys"
        @click="emit('reload')"
      >
        {{ t('security.retryButton') }}
      </button>
    </div>

    <p v-else-if="passkeys.length === 0" class="state-box" data-testid="passkeys-empty">
      {{ t('security.passkeysEmpty') }}
    </p>

    <ul v-else class="passkey-list" data-testid="passkey-list">
      <li v-for="item in passkeys" :key="item.id" class="passkey-row">
        <div class="passkey-main">
          <div v-if="editingId === item.id" class="rename-row">
            <label :for="`rename-${item.id}`" class="field-label">
              {{ t('security.renameInputLabel') }}
            </label>
            <div class="action-cluster">
              <input
                :id="`rename-${item.id}`"
                v-model="editingLabel"
                type="text"
                maxlength="100"
                :disabled="savingRenameId === item.id"
                class="field-input"
                data-testid="rename-passkey-input"
              />
              <button
                type="button"
                class="primary-btn"
                :disabled="savingRenameId === item.id"
                data-testid="save-rename-button"
                @click="emit('saveRename', item.id)"
              >
                {{
                  savingRenameId === item.id
                    ? t('security.savingRenameButton')
                    : t('security.saveRenameButton')
                }}
              </button>
              <button
                type="button"
                class="secondary-btn"
                :disabled="savingRenameId === item.id"
                @click="emit('cancelRename')"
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
                  item.backup_eligible ? t('security.syncedBadge') : t('security.deviceBoundBadge')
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

        <div v-if="editingId !== item.id" class="action-cluster">
          <template v-if="confirmingDeleteId === item.id">
            <button
              type="button"
              class="danger-btn"
              :disabled="deletingId === item.id"
              data-testid="confirm-delete-passkey"
              @click="emit('confirmDelete', item.id)"
            >
              {{
                deletingId === item.id
                  ? t('security.deletingButton')
                  : t('security.confirmDeleteButton')
              }}
            </button>
            <button
              type="button"
              class="secondary-btn"
              :disabled="deletingId === item.id"
              @click="emit('cancelDelete')"
            >
              {{ t('security.cancelButton') }}
            </button>
          </template>
          <template v-else>
            <button
              type="button"
              class="secondary-btn"
              data-testid="rename-passkey-button"
              @click="emit('beginRename', item)"
            >
              {{ t('security.renameButton') }}
            </button>
            <button
              type="button"
              class="danger-btn"
              data-testid="delete-passkey-button"
              @click="emit('requestDelete', item.id)"
            >
              {{ t('security.deleteButton') }}
            </button>
          </template>
        </div>
      </li>
    </ul>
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

.muted-text {
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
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

.inline-form {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  margin-bottom: var(--space-4);
}

.grow-field {
  flex: 1;
  min-width: var(--size-menu-min);
}

.align-end {
  align-self: flex-end;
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

.state-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  margin: 0;
  padding: var(--space-4);
  border: var(--table-border-line);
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
  border: var(--table-border-line);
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
  border: var(--border-width-thin) solid var(--button-primary-bg);
}

.secondary-btn {
  font-weight: 500;
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
}

.danger-btn {
  font-weight: 600;
  background: var(--button-bg);
  color: var(--color-status-alert);
  border: var(--border-width-thin) solid var(--color-border-alert);
}

.primary-btn:disabled,
.secondary-btn:disabled,
.danger-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
