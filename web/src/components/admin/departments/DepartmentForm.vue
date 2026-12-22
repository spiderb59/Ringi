<script setup lang="ts">
import { reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  AdminDepartmentDetail,
  DepartmentTier,
  UserDirectoryItem,
} from '../../../api/client'
import type { DepartmentSavePayload } from '../../../composables/useAdminDepartments'

const props = defineProps<{
  editingDepartment: AdminDepartmentDetail | null
  directory: UserDirectoryItem[]
  saving: boolean
}>()

const emit = defineEmits<{
  save: [payload: DepartmentSavePayload]
  cancel: []
}>()

const { t, locale } = useI18n()

const form = reactive({
  code: '',
  name_ja: '',
  name_en: '',
  primary_section_chief_id: '',
  primary_department_head_id: '',
  is_active: true,
})

function syncForm(dept: AdminDepartmentDetail | null): void {
  if (dept) {
    form.code = dept.code
    form.name_ja = dept.name_ja
    form.name_en = dept.name_en
    form.primary_section_chief_id = dept.primary_section_chief_id ?? ''
    form.primary_department_head_id = dept.primary_department_head_id ?? ''
    form.is_active = dept.is_active
    return
  }
  form.code = ''
  form.name_ja = ''
  form.name_en = ''
  form.primary_section_chief_id = ''
  form.primary_department_head_id = ''
  form.is_active = true
}

watch(() => props.editingDepartment, syncForm, { immediate: true })

function candidatesFor(deptId: string, tier: DepartmentTier): UserDirectoryItem[] {
  return props.directory.filter((u) => u.department_id === deptId && u.department_tier === tier)
}

function userDisplayName(u: UserDirectoryItem): string {
  return locale.value === 'ja' ? u.display_name_ja : u.display_name_en
}

function handleSubmit(): void {
  const common = {
    name_ja: form.name_ja.trim(),
    name_en: form.name_en.trim(),
    primary_section_chief_id: form.primary_section_chief_id || null,
    primary_department_head_id: form.primary_department_head_id || null,
    is_active: form.is_active,
  }
  if (props.editingDepartment) {
    emit('save', { id: props.editingDepartment.id, data: common })
    return
  }
  emit('save', { id: null, data: { code: form.code.trim(), ...common } })
}
</script>

<template>
  <form class="panel form-grid" data-testid="department-form" @submit.prevent="handleSubmit">
    <h3>
      {{
        editingDepartment
          ? t('admin.departments.editHeading')
          : t('admin.departments.createHeading')
      }}
    </h3>
    <label class="field">
      <span>{{ t('admin.departments.codeLabel') }}</span>
      <input
        v-model="form.code"
        type="text"
        required
        autocomplete="off"
        :disabled="editingDepartment !== null"
        data-testid="dept-input-code"
      />
    </label>
    <label class="field">
      <span>{{ t('admin.departments.nameJaLabel') }}</span>
      <input
        v-model="form.name_ja"
        type="text"
        required
        autocomplete="off"
        data-testid="dept-input-name-ja"
      />
    </label>
    <label class="field">
      <span>{{ t('admin.departments.nameEnLabel') }}</span>
      <input
        v-model="form.name_en"
        type="text"
        required
        autocomplete="off"
        data-testid="dept-input-name-en"
      />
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
    <div class="form-actions">
      <button type="submit" class="btn btn-primary" :disabled="saving" data-testid="dept-submit">
        {{
          saving
            ? t('admin.saving')
            : editingDepartment
              ? t('admin.save')
              : t('admin.departments.createButton')
        }}
      </button>
      <button v-if="editingDepartment" type="button" class="btn" @click="emit('cancel')">
        {{ t('admin.cancel') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.panel h3 {
  margin: 0 0 var(--space-1);
}
.form-grid {
  display: grid;
  gap: var(--space-3);
}
.field {
  display: grid;
  gap: var(--space-1);
}
.field input,
.field select {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
}
.checkbox-field {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}
.form-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}
.btn {
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
}
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}
.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
}
</style>
