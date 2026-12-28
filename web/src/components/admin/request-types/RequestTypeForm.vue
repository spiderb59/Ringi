<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AmountPolicy, RequestTypeDetail } from '../../../api/client'
import type { RequestTypeSavePayload } from '../../../composables/useAdminRequestTypes'

const props = defineProps<{
  existing: RequestTypeDetail | null
  saving: boolean
  error: string | null
}>()

const emit = defineEmits<{
  save: [payload: RequestTypeSavePayload]
  cancel: []
}>()

const { t } = useI18n()

interface RequestTypeFormState {
  code: string
  name_ja: string
  name_en: string
  description_ja: string
  description_en: string
  amount_policy: AmountPolicy
  is_active: boolean
}

const form = reactive<RequestTypeFormState>({
  code: '',
  name_ja: '',
  name_en: '',
  description_ja: '',
  description_en: '',
  amount_policy: 'required',
  is_active: true,
})
const localError = ref<string | null>(null)

watch(
  () => props.existing,
  (val) => {
    if (val) {
      form.code = val.code
      form.name_ja = val.name_ja
      form.name_en = val.name_en
      form.description_ja = val.description_ja
      form.description_en = val.description_en
      form.amount_policy = val.amount_policy
      form.is_active = val.is_active
    } else {
      form.code = ''
      form.name_ja = ''
      form.name_en = ''
      form.description_ja = ''
      form.description_en = ''
      form.amount_policy = 'required'
      form.is_active = true
    }
    localError.value = null
  },
  { immediate: true },
)

function handleSubmit(): void {
  localError.value = null
  const trimmedCode = form.code.trim()
  const trimmedJa = form.name_ja.trim()
  const trimmedEn = form.name_en.trim()
  if ((!props.existing && !trimmedCode) || !trimmedJa || !trimmedEn) {
    localError.value = t('admin.requestTypes.validationRequired')
    return
  }
  if (!props.existing) {
    emit('save', {
      id: null,
      data: {
        code: trimmedCode,
        name_ja: trimmedJa,
        name_en: trimmedEn,
        description_ja: form.description_ja.trim(),
        description_en: form.description_en.trim(),
        amount_policy: form.amount_policy,
        field_defs: [],
        is_active: form.is_active,
      },
    })
    return
  }
  emit('save', {
    id: props.existing.id,
    code: props.existing.code,
    data: {
      name_ja: trimmedJa,
      name_en: trimmedEn,
      description_ja: form.description_ja.trim(),
      description_en: form.description_en.trim(),
      amount_policy: form.amount_policy,
      field_defs: props.existing.field_defs,
      is_active: form.is_active,
    },
  })
}
</script>

<template>
  <form class="card-form" novalidate data-testid="request-type-form" @submit.prevent="handleSubmit">
    <div
      v-if="localError || error"
      class="form-error"
      role="alert"
      aria-live="assertive"
      data-testid="request-type-form-error"
    >
      {{ localError || error }}
    </div>

    <div class="field-grid">
      <div class="field">
        <label for="rt-code">{{ t('admin.requestTypes.codeLabel') }}</label>
        <input
          id="rt-code"
          v-model="form.code"
          type="text"
          maxlength="64"
          :readonly="Boolean(existing)"
          :required="!existing"
          data-testid="rt-input-code"
        />
      </div>

      <div class="field">
        <label for="rt-amount-policy">{{ t('admin.requestTypes.amountPolicyLabel') }}</label>
        <select
          id="rt-amount-policy"
          v-model="form.amount_policy"
          data-testid="rt-select-amount-policy"
        >
          <option value="required">{{ t('admin.requestTypes.policy.required') }}</option>
          <option value="optional">{{ t('admin.requestTypes.policy.optional') }}</option>
          <option value="none">{{ t('admin.requestTypes.policy.none') }}</option>
        </select>
      </div>

      <div class="field">
        <label for="rt-name-ja">{{ t('admin.requestTypes.nameJaLabel') }}</label>
        <input
          id="rt-name-ja"
          v-model="form.name_ja"
          type="text"
          required
          data-testid="rt-input-name-ja"
        />
      </div>

      <div class="field">
        <label for="rt-name-en">{{ t('admin.requestTypes.nameEnLabel') }}</label>
        <input
          id="rt-name-en"
          v-model="form.name_en"
          type="text"
          required
          data-testid="rt-input-name-en"
        />
      </div>

      <div class="field">
        <label for="rt-desc-ja">{{ t('admin.requestTypes.descJaLabel') }}</label>
        <textarea
          id="rt-desc-ja"
          v-model="form.description_ja"
          rows="2"
          data-testid="rt-input-desc-ja"
        />
      </div>

      <div class="field">
        <label for="rt-desc-en">{{ t('admin.requestTypes.descEnLabel') }}</label>
        <textarea
          id="rt-desc-en"
          v-model="form.description_en"
          rows="2"
          data-testid="rt-input-desc-en"
        />
      </div>
    </div>

    <label class="checkbox-row">
      <input v-model="form.is_active" type="checkbox" data-testid="rt-checkbox-active" />
      <span>{{ t('admin.requestTypes.activeLabel') }}</span>
    </label>

    <div class="form-actions">
      <button type="button" class="btn-secondary" data-testid="rt-cancel" @click="emit('cancel')">
        {{ t('admin.requestTypes.cancelButton') }}
      </button>
      <button type="submit" class="btn-primary" :disabled="saving" data-testid="rt-submit">
        {{ saving ? t('admin.requestTypes.savingButton') : t('admin.requestTypes.saveButton') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.card-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  padding: var(--card-padding);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  background: var(--card-bg);
}

.form-error {
  padding: var(--space-3);
  border: var(--border-width-thin) solid var(--color-border-alert);
  border-radius: var(--radius-sm);
  color: var(--color-status-alert);
  background: var(--color-bg-canvas);
  font-size: var(--font-size-sm);
}

.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}

@media (max-width: 56.25em) {
  .field-grid {
    grid-template-columns: 1fr;
  }
}

.field {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.field label {
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.field input,
.field select,
.field textarea {
  padding: var(--input-padding-y) var(--input-padding-x);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  background: var(--input-bg);
  color: var(--color-text-primary);
  font: inherit;
}

.field input[readonly] {
  background: var(--color-bg-canvas);
  color: var(--color-text-muted);
}

.checkbox-row {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
  padding-top: var(--space-2);
  border-top: var(--card-border-line);
}

.btn-primary,
.btn-secondary {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-primary {
  border: var(--border-width-thin) solid var(--button-primary-bg);
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-secondary {
  border: var(--button-border-line);
  background: var(--button-bg);
  color: var(--button-fg);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
