<script setup lang="ts">
import { onMounted, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDelegations } from '../composables/useDelegations'
import { useFormatters } from '../composables/useFormatters'
import { useLocalized } from '../composables/useLocalized'

const { t } = useI18n()
const fmt = useFormatters()
const { pick } = useLocalized()
const del = useDelegations()

const form = reactive({
  delegate_id: '',
  starts_at: '',
  ends_at: '',
  reason: '',
})

async function handleCreate(): Promise<void> {
  const ok = await del.createDelegation({
    delegate_id: form.delegate_id,
    starts_at: new Date(form.starts_at).toISOString(),
    ends_at: new Date(form.ends_at).toISOString(),
    reason: form.reason.trim(),
  })
  if (ok) {
    form.delegate_id = ''
    form.starts_at = ''
    form.ends_at = ''
    form.reason = ''
  }
}

onMounted(() => {
  void del.reload()
})
</script>

<template>
  <section class="page" data-testid="delegation-settings-view">
    <header class="page-header">
      <h1 class="page-title">{{ t('delegations.title') }}</h1>
      <p class="page-subtitle">{{ t('delegations.subtitle') }}</p>
    </header>

    <form class="panel form-grid" data-testid="delegation-form" @submit.prevent="handleCreate">
      <label class="field">
        <span>{{ t('delegations.delegateLabel') }} *</span>
        <select v-model="form.delegate_id" class="input" required>
          <option value="" disabled>{{ t('delegations.selectPlaceholder') }}</option>
          <option v-for="u in del.users.value" :key="u.id" :value="u.id">
            {{ pick(u, 'display_name') }}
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
        <button type="submit" class="btn btn-primary" :disabled="del.saving.value">
          {{ t('delegations.createBtn') }}
        </button>
      </div>
    </form>

    <div v-if="del.loadError.value" class="panel error-panel" role="alert">
      <p>{{ del.loadError.value }}</p>
      <button type="button" class="btn" @click="del.reload">{{ t('workflow.retry') }}</button>
    </div>

    <div class="panel" :aria-busy="del.loading.value">
      <div v-if="del.loading.value && del.delegations.value.length === 0" class="empty">
        {{ t('workflow.loading') }}
      </div>
      <div v-else-if="del.delegations.value.length === 0" class="empty">
        {{ t('delegations.empty') }}
      </div>
      <ul v-else class="del-list">
        <li v-for="d in del.delegations.value" :key="d.id" class="del-item">
          <div>
            <div class="mono">{{ fmt.dateTime(d.starts_at) }} → {{ fmt.dateTime(d.ends_at) }}</div>
            <div class="muted">{{ d.reason || '—' }}</div>
          </div>
          <button
            v-if="!d.revoked_at"
            type="button"
            class="btn btn-danger"
            :disabled="del.saving.value"
            @click="del.revokeDelegation(d.id)"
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
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.error-panel {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  border-color: var(--color-border-alert);
  color: var(--color-status-alert);
}
.error-panel p {
  margin: 0;
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-3);
}
@media (max-width: 56.25em) {
  .form-grid {
    grid-template-columns: 1fr;
  }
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
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  background: var(--input-bg);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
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
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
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
.btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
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
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3);
  border: var(--table-border-line);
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
