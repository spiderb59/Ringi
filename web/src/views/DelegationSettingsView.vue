<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getActiveApiClient, type DelegationItem, type UserDirectoryItem } from '../api/client'
import { useFormatters } from '../composables/useFormatters'
import { useToast } from '../composables/useToast'
import { localizeApiError } from '../i18n/errors'

const { t, locale } = useI18n()
const fmt = useFormatters()
const toast = useToast()

const loading = ref(false)
const saving = ref(false)
const delegations = ref<DelegationItem[]>([])
const users = ref<UserDirectoryItem[]>([])

const form = reactive({
  delegate_id: '',
  starts_at: '',
  ends_at: '',
  reason: '',
})

async function reload(): Promise<void> {
  loading.value = true
  try {
    const api = getActiveApiClient()
    const [delRes, dirRes] = await Promise.all([
      api.listDelegations({ limit: 50, offset: 0 }),
      api.listUserDirectory({ limit: 100, offset: 0 }),
    ])
    delegations.value = delRes.delegations
    users.value = dirRes.users
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  } finally {
    loading.value = false
  }
}

async function create(): Promise<void> {
  saving.value = true
  try {
    await getActiveApiClient().createDelegation({
      delegate_id: form.delegate_id,
      starts_at: new Date(form.starts_at).toISOString(),
      ends_at: new Date(form.ends_at).toISOString(),
      reason: form.reason.trim(),
    })
    form.delegate_id = ''
    form.starts_at = ''
    form.ends_at = ''
    form.reason = ''
    toast.showSuccess(t('delegations.toastCreated'))
    await reload()
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  } finally {
    saving.value = false
  }
}

async function revoke(id: string): Promise<void> {
  saving.value = true
  try {
    await getActiveApiClient().revokeDelegation(id)
    toast.showSuccess(t('delegations.toastRevoked'))
    await reload()
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void reload()
})
</script>

<template>
  <section class="page" data-testid="delegation-settings-view">
    <header class="page-header">
      <h1 class="page-title">{{ t('delegations.title') }}</h1>
      <p class="page-subtitle">{{ t('delegations.subtitle') }}</p>
    </header>

    <form class="panel form-grid" data-testid="delegation-form" @submit.prevent="create">
      <label class="field">
        <span>{{ t('delegations.delegateLabel') }} *</span>
        <select v-model="form.delegate_id" class="input" required>
          <option value="" disabled>{{ t('delegations.selectPlaceholder') }}</option>
          <option v-for="u in users" :key="u.id" :value="u.id">
            {{ locale === 'en' ? u.display_name_en : u.display_name_ja }}
          </option>
        </select>
      </label>
      <label class="field">
        <span>{{ t('delegations.startsAtLabel') }} *</span>
        <input v-model="form.starts_at" type="datetime-local" class="input" required />
      </label>
      <label class="field">
        <span>{{ t('delegations.endsAtLabel') }} *</span>
        <input v-model="form.ends_at" type="datetime-local" class="input" required />
      </label>
      <label class="field">
        <span>{{ t('delegations.reasonLabel') }}</span>
        <input v-model="form.reason" type="text" class="input" maxlength="500" />
      </label>
      <div class="actions">
        <button type="submit" class="btn btn-primary" :disabled="saving">
          {{ t('delegations.createBtn') }}
        </button>
      </div>
    </form>

    <div class="panel" :aria-busy="loading">
      <div v-if="delegations.length === 0" class="empty">{{ t('delegations.empty') }}</div>
      <ul v-else class="del-list">
        <li v-for="d in delegations" :key="d.id" class="del-item">
          <div>
            <div class="mono">{{ fmt.dateTime(d.starts_at) }} → {{ fmt.dateTime(d.ends_at) }}</div>
            <div class="muted">{{ d.reason || '—' }}</div>
          </div>
          <button
            v-if="!d.revoked_at"
            type="button"
            class="btn btn-danger"
            :disabled="saving"
            @click="revoke(d.id)"
          >
            {{ t('delegations.revokeBtn') }}
          </button>
          <span v-else class="muted">{{ t('delegations.revoked') }}</span>
        </li>
      </ul>
    </div>
  </section>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.page-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}
.page-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-3);
}
.field {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  font-size: var(--font-size-sm);
  font-weight: 600;
}
.input {
  min-height: var(--size-control-min-h);
  padding: var(--input-padding-y) var(--input-padding-x);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  background: var(--input-bg);
  font-size: var(--font-size-sm);
}
.actions {
  grid-column: 1 / -1;
  display: flex;
  justify-content: flex-end;
}
.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  font-weight: 600;
  cursor: pointer;
}
.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}
.btn-danger {
  color: var(--color-status-alert);
  border-color: var(--color-border-alert);
}
.del-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.del-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
}
.mono {
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
}
.muted,
.empty {
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}
</style>
