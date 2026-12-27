<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useWorkflow } from '../composables/useWorkflow'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const wf = useWorkflow()

const editId = computed(() => (typeof route.params.id === 'string' ? route.params.id : ''))
const isEdit = computed(() => Boolean(editId.value))
const isResubmit = computed(() => wf.detail.value?.status === 'returned')
const currentLocale = computed<'ja' | 'en'>(() => (locale.value === 'en' ? 'en' : 'ja'))

const form = reactive({
  request_type_id: '',
  title: '',
  amount_yen: '',
  details: '',
})
const fieldValues = reactive<Record<string, string>>({})
const selectedType = computed(() =>
  wf.requestTypes.value.find((rt) => rt.id === form.request_type_id),
)

const amountNumber = computed<number | null>(() => {
  const raw = String(form.amount_yen).trim()
  if (!raw) return null
  const n = Number(raw)
  return Number.isFinite(n) && n >= 0 ? Math.trunc(n) : null
})

watch([() => form.request_type_id, amountNumber], ([typeId, amt]) => {
  if (typeId) {
    void wf.loadPreview(typeId, amt)
  }
})

function buildFieldValues(): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  for (const def of selectedType.value?.field_defs ?? []) {
    const raw = fieldValues[def.key] ?? ''
    if (raw !== '') {
      out[def.key] = def.kind === 'number' ? Number(raw) : raw
    }
  }
  return out
}

async function saveDraft(): Promise<void> {
  if (isEdit.value) {
    const res = await wf.updateDraft(editId.value, {
      title: form.title.trim(),
      amount_yen: amountNumber.value,
      details: form.details,
      field_values: buildFieldValues(),
    })
    if (res) {
      await router.push(`/requests/${encodeURIComponent(res.id)}`)
    }
    return
  }
  const created = await wf.createDraft({
    request_type_id: form.request_type_id,
    title: form.title.trim(),
    amount_yen: amountNumber.value,
    details: form.details,
    field_values: buildFieldValues(),
  })
  if (created) {
    await router.push(`/requests/${encodeURIComponent(created.id)}`)
  }
}

async function saveAndSubmit(): Promise<void> {
  if (isResubmit.value) {
    const res = await wf.resubmit(editId.value, {
      title: form.title.trim(),
      amount_yen: amountNumber.value,
      details: form.details,
      field_values: buildFieldValues(),
    })
    if (res) {
      await router.push(`/requests/${encodeURIComponent(res.id)}`)
    }
    return
  }
  let targetId = editId.value
  if (!targetId) {
    const created = await wf.createDraft({
      request_type_id: form.request_type_id,
      title: form.title.trim(),
      amount_yen: amountNumber.value,
      details: form.details,
      field_values: buildFieldValues(),
    })
    if (!created) return
    targetId = created.id
  } else {
    const updated = await wf.updateDraft(targetId, {
      title: form.title.trim(),
      amount_yen: amountNumber.value,
      details: form.details,
      field_values: buildFieldValues(),
    })
    if (!updated) return
  }
  const submitted = await wf.submitDraft(targetId)
  if (submitted) {
    await router.push(`/requests/${encodeURIComponent(submitted.id)}`)
  }
}

onMounted(async () => {
  await wf.loadComposeOptions()
  if (editId.value) {
    const existing = await wf.fetchDetail(editId.value)
    if (existing) {
      form.request_type_id = existing.request_type_id
      form.title = existing.title
      form.amount_yen = existing.amount_yen != null ? String(existing.amount_yen) : ''
      form.details = existing.details ?? ''
      for (const [k, v] of Object.entries(existing.field_values ?? {})) {
        fieldValues[k] = String(v ?? '')
      }
      await wf.loadPreview(existing.request_type_id, existing.amount_yen ?? null)
    }
  } else if (wf.requestTypes.value.length > 0) {
    form.request_type_id = wf.requestTypes.value[0].id
  }
})
</script>

<template>
  <section class="page" data-testid="request-compose-view">
    <nav class="breadcrumbs" :aria-label="t('common.breadcrumb')">
      <button type="button" class="crumb-link" @click="router.push('/requests')">
        {{ t('workflow.myTitle') }}
      </button>
      <span aria-hidden="true">/</span>
      <span>{{ isEdit ? t('workflow.editTitle') : t('workflow.composeTitle') }}</span>
    </nav>

    <header class="page-header">
      <h1 class="page-title">
        {{
          isResubmit
            ? t('workflow.resubmitTitle')
            : isEdit
              ? t('workflow.editTitle')
              : t('workflow.composeTitle')
        }}
      </h1>
    </header>

    <div class="compose-grid">
      <form class="panel form-panel" @submit.prevent="saveAndSubmit">
        <div class="field-group">
          <label for="compose-type" class="field-label">{{ t('workflow.fieldType') }}</label>
          <select
            id="compose-type"
            v-model="form.request_type_id"
            class="input"
            :disabled="isEdit"
            required
            data-testid="compose-type-select"
          >
            <option v-for="rt in wf.requestTypes.value" :key="rt.id" :value="rt.id">
              {{ currentLocale === 'en' ? rt.name_en : rt.name_ja }}
            </option>
          </select>
        </div>

        <div class="field-group">
          <label for="compose-title" class="field-label">{{ t('workflow.colTitle') }} *</label>
          <input
            id="compose-title"
            v-model="form.title"
            type="text"
            class="input"
            required
            data-testid="compose-title-input"
          />
        </div>

        <div v-if="selectedType?.amount_policy !== 'none'" class="field-group">
          <label for="compose-amount" class="field-label">
            {{ t('workflow.colAmount') }}
            <span v-if="selectedType?.amount_policy === 'required'">*</span>
          </label>
          <input
            id="compose-amount"
            v-model="form.amount_yen"
            type="number"
            min="0"
            step="1"
            class="input mono"
            :required="selectedType?.amount_policy === 'required'"
            data-testid="compose-amount-input"
          />
        </div>

        <div v-for="def in selectedType?.field_defs ?? []" :key="def.key" class="field-group">
          <label :for="`field-${def.key}`" class="field-label">
            {{ currentLocale === 'en' ? def.label_en : def.label_ja }}
            <span v-if="def.required">*</span>
          </label>
          <input
            :id="`field-${def.key}`"
            v-model="fieldValues[def.key]"
            :type="def.kind === 'number' ? 'number' : def.kind === 'date' ? 'date' : 'text'"
            class="input"
            :required="def.required"
            :data-testid="`compose-field-${def.key}`"
          />
        </div>

        <div class="field-group">
          <label for="compose-details" class="field-label">{{ t('workflow.fieldDetails') }}</label>
          <textarea
            id="compose-details"
            v-model="form.details"
            rows="4"
            class="input textarea"
            data-testid="compose-details-input"
          />
        </div>

        <div class="form-actions">
          <button type="button" class="btn btn-ghost" @click="router.push('/requests')">
            {{ t('common.cancel') }}
          </button>
          <button
            v-if="!isResubmit"
            type="button"
            class="btn"
            :disabled="wf.saving.value"
            data-testid="compose-save-draft-btn"
            @click="saveDraft"
          >
            {{ t('workflow.saveDraft') }}
          </button>
          <button
            type="submit"
            class="btn btn-primary"
            :disabled="wf.saving.value"
            data-testid="compose-submit-btn"
          >
            {{ isResubmit ? t('workflow.resubmit') : t('workflow.submit') }}
          </button>
        </div>
      </form>

      <aside class="panel preview-panel" data-testid="chain-preview-panel">
        <h2 class="preview-title">{{ t('workflow.chainPreviewTitle') }}</h2>
        <p class="preview-hint">{{ t('workflow.chainPreviewHint') }}</p>
        <ol v-if="wf.preview.value && wf.preview.value.steps.length > 0" class="preview-steps">
          <li v-for="step in wf.preview.value.steps" :key="step.position" class="preview-step">
            <span class="step-pos">{{ step.position }}</span>
            <div>
              <div class="step-name">
                {{ currentLocale === 'en' ? step.name_en : step.name_ja }}
              </div>
              <div class="step-assignee">
                {{ currentLocale === 'en' ? step.approver_name_en : step.approver_name_ja }}
              </div>
            </div>
          </li>
        </ol>
        <p v-else class="preview-empty">{{ t('workflow.chainPreviewEmpty') }}</p>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.breadcrumbs {
  display: flex;
  gap: var(--space-2);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.crumb-link {
  border: none;
  background: transparent;
  padding: 0;
  color: var(--color-text-accent);
  cursor: pointer;
}

.page-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}

.compose-grid {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: var(--space-4);
  align-items: start;
}

@media (max-width: 56.25em) {
  .compose-grid {
    grid-template-columns: 1fr;
  }
}

.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.form-panel {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.field-label {
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.input {
  min-height: var(--size-control-min-h);
  padding: var(--input-padding-y) var(--input-padding-x);
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
}

.textarea {
  resize: vertical;
}

.mono {
  font-family: var(--font-mono);
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-2);
  padding-top: var(--space-2);
}

.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-ghost {
  background: transparent;
  border-color: transparent;
  color: var(--color-text-muted);
}

.preview-title {
  margin: 0 0 var(--space-1);
  font-size: var(--font-size-base);
  color: var(--color-text-accent);
}

.preview-hint,
.preview-empty {
  margin: 0 0 var(--space-3);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.preview-steps {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.preview-step {
  display: flex;
  gap: var(--space-3);
  align-items: center;
  padding: var(--space-2) var(--space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
}

.step-pos {
  width: var(--space-6);
  height: var(--space-6);
  border-radius: var(--radius-lg);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  font-size: var(--font-size-xs);
  font-weight: 700;
  flex-shrink: 0;
}

.step-name {
  font-size: var(--font-size-sm);
  font-weight: 600;
}

.step-assignee {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
</style>
