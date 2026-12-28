<script setup lang="ts">
import { reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminDepartmentDetail, DepartmentTier, UserDirectoryItem } from '../../../api/client'
import type { DepartmentSavePayload } from '../../../composables/useAdminDepartments'
import { useLocalized } from '../../../composables/useLocalized'

const props = defineProps<{
  editingDepartment: AdminDepartmentDetail | null
  directory: UserDirectoryItem[]
  saving: boolean
}>()

const emit = defineEmits<{
  save: [payload: DepartmentSavePayload]
  cancel: []
  dirtyChange: [dirty: boolean]
}>()

const { t } = useI18n()
const { pick } = useLocalized()
const fieldErrors = reactive<Record<string, string>>({})
let initialSnapshot = ''

const form = reactive({
  code: '',
  name_ja: '',
  name_en: '',
  primary_section_chief_id: '',
  primary_department_head_id: '',
  is_active: true,
})

function snapshot(): string {
  return JSON.stringify(form)
}

function syncForm(dept: AdminDepartmentDetail | null): void {
  if (dept) {
    form.code = dept.code
    form.name_ja = dept.name_ja
    form.name_en = dept.name_en
    form.primary_section_chief_id = dept.primary_section_chief_id ?? ''
    form.primary_department_head_id = dept.primary_department_head_id ?? ''
    form.is_active = dept.is_active
  } else {
    form.code = ''
    form.name_ja = ''
    form.name_en = ''
    form.primary_section_chief_id = ''
    form.primary_department_head_id = ''
    form.is_active = true
  }
  Object.keys(fieldErrors).forEach((k) => delete fieldErrors[k])
  initialSnapshot = snapshot()
  emit('dirtyChange', false)
}

watch(() => props.editingDepartment, syncForm, { immediate: true })
watch(form, () => emit('dirtyChange', snapshot() !== initialSnapshot), { deep: true })

function candidatesFor(deptId: string, tier: DepartmentTier): UserDirectoryItem[] {
  return props.directory.filter((u) => u.department_id === deptId && u.department_tier === tier)
}

function userDisplayName(u: UserDirectoryItem): string {
  return pick(u, 'display_name')
}

function validate(): boolean {
  Object.keys(fieldErrors).forEach((k) => delete fieldErrors[k])
  if (!props.editingDepartment && !form.code.trim()) {
    fieldErrors.code = t('admin.departments.codeRequired')
  }
  if (!form.name_ja.trim()) {
    fieldErrors.name_ja = t('admin.departments.nameJaRequired')
  }
  if (!form.name_en.trim()) {
    fieldErrors.name_en = t('admin.departments.nameEnRequired')
  }
  return Object.keys(fieldErrors).length === 0
}

function handleSubmit(): void {
  if (!validate()) return
  const common = {
    name_ja: form.name_ja.trim(),
    name_en: form.name_en.trim(),
    primary_section_chief_id: form.primary_section_chief_id || null,
    primary_department_head_id: form.primary_department_head_id || null,
    is_active: form.is_active,
  }
  if (props.editingDepartment) {
    emit('save', {
      id: props.editingDepartment.id,
      code: props.editingDepartment.code,
      data: common,
    })
    return
  }
  emit('save', { id: null, data: { code: form.code.trim(), ...common } })
}
</script>

<template>
  <form
    class="panel form-grid"
    novalidate
    data-testid="department-form"
    @submit.prevent="handleSubmit"
  >
    <p class="required-hint">{{ t('common.requiredHint') }}</p>

    <label class="field">
      <span>
        {{ t('admin.departments.codeLabel') }}
        <span v-if="!editingDepartment" aria-hidden="true">*</span>
      </span>
      <input
        v-model="form.code"
        type="text"
        required
        autocomplete="off"
        :disabled="editingDepartment !== null"
        :aria-invalid="Boolean(fieldErrors.code)"
        data-testid="dept-input-code"
      />
      <span v-if="fieldErrors.code" class="field-error" role="alert">{{ fieldErrors.code }}</span>
    </label>

    <label class="field">
      <span>{{ t('admin.departments.nameJaLabel') }} <span aria-hidden="true">*</span></span>
      <input
        v-model="form.name_ja"
        type="text"
        required
        autocomplete="off"
        :aria-invalid="Boolean(fieldErrors.name_ja)"
        data-testid="dept-input-name-ja"
      />
      <span v-if="fieldErrors.name_ja" class="field-error" role="alert">
        {{ fieldErrors.name_ja }}
      </span>
    </label>

    <label class="field">
      <span>{{ t('admin.departments.nameEnLabel') }} <span aria-hidden="true">*</span></span>
      <input
        v-model="form.name_en"
        type="text"
        required
        autocomplete="off"
        :aria-invalid="Boolean(fieldErrors.name_en)"
        data-testid="dept-input-name-en"
      />
      <span v-if="fieldErrors.name_en" class="field-error" role="alert">
        {{ fieldErrors.name_en }}
      </span>
    </label>

    <label v-if="editingDepartment" class="field">
      <span>{{ t('admin.departments.primaryChiefLabel') }}</span>
      <select v-model="form.primary_section_chief_id" data-testid="dept-select-chief">
        <option value="">{{ t('admin.none') }}</option>
        <option
          v-for="u in candidatesFor(editingDepartment.id, 'manager')"
          :key="u.id"
          :value="u.id"
        >
          {{ userDisplayName(u) }}
        </option>
      </select>
    </label>

    <label v-if="editingDepartment" class="field">
      <span>{{ t('admin.departments.primaryHeadLabel') }}</span>
      <select v-model="form.primary_department_head_id" data-testid="dept-select-head">
        <option value="">{{ t('admin.none') }}</option>
        <option
          v-for="u in candidatesFor(editingDepartment.id, 'department_head')"
          :key="u.id"
          :value="u.id"
        >
          {{ userDisplayName(u) }}
        </option>
      </select>
    </label>

    <label class="checkbox-field">
      <input v-model="form.is_active" type="checkbox" />
      <span>{{ t('admin.departments.activeLabel') }}</span>
    </label>

    <div class="sticky-actions">
      <button type="submit" class="btn btn-primary" :disabled="saving" data-testid="dept-submit">
        {{
          saving
            ? t('admin.saving')
            : editingDepartment
              ? t('admin.save')
              : t('admin.departments.createButton')
        }}
      </button>
      <button type="button" class="btn" data-testid="dept-cancel" @click="emit('cancel')">
        {{ t('admin.cancel') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.required-hint {
  margin: 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.form-grid {
  display: grid;
  gap: var(--space-4);
  max-width: var(--size-form-max);
}
.field {
  display: grid;
  gap: var(--space-1);
  font-size: var(--font-size-sm);
}
.field input,
.field select {
  width: 100%;
  background: var(--input-bg);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
}
.field-error {
  font-size: var(--font-size-xs);
  color: var(--color-status-alert);
}
.checkbox-field {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--font-size-sm);
}
.sticky-actions {
  position: sticky;
  bottom: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  padding-top: var(--space-3);
  background: var(--card-bg);
  border-top: var(--card-border-line);
}
.btn {
  min-height: var(--size-control-min-h);
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  font-size: var(--font-size-sm);
  cursor: pointer;
}
.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
  font-weight: 600;
}
.btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
