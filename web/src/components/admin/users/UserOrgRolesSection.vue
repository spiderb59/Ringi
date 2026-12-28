<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type {
  AdminDepartmentDetail,
  AdminUserDetail,
  DepartmentTier,
  RoleDetail,
} from '../../../api/client'
import { useLocalized } from '../../../composables/useLocalized'

export interface UserOrgRolesValue {
  department_id: string
  department_tier: DepartmentTier
  reports_to_id: string
  is_finance_approver: boolean
  is_active: boolean
  role_ids: string[]
}

const props = defineProps<{
  modelValue: UserOrgRolesValue
  isEditing: boolean
  departments: AdminDepartmentDetail[]
  reportsToCandidates: AdminUserDetail[]
  roles: RoleDetail[]
  canManageUsers: boolean
  canManageRbac: boolean
  fieldErrors: Record<string, string>
}>()

const emit = defineEmits<{
  'update:modelValue': [next: UserOrgRolesValue]
}>()

const { t } = useI18n()
const { pick } = useLocalized()

function update<K extends keyof UserOrgRolesValue>(key: K, value: UserOrgRolesValue[K]): void {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}

function onSelectString(key: 'department_id' | 'reports_to_id', event: Event): void {
  if (event.target instanceof HTMLSelectElement) {
    update(key, event.target.value)
  }
}

function onTierChange(event: Event): void {
  if (event.target instanceof HTMLSelectElement) {
    const val = event.target.value
    if (val === 'employee' || val === 'manager' || val === 'department_head') {
      update('department_tier', val)
    }
  }
}

function onCheckboxChange(key: 'is_finance_approver' | 'is_active', event: Event): void {
  if (event.target instanceof HTMLInputElement) {
    update(key, event.target.checked)
  }
}

function onRoleToggle(roleId: string, event: Event): void {
  if (!(event.target instanceof HTMLInputElement)) return
  const next = event.target.checked
    ? [...new Set([...props.modelValue.role_ids, roleId])]
    : props.modelValue.role_ids.filter((id) => id !== roleId)
  update('role_ids', next)
}
</script>

<template>
  <label class="field">
    <span>{{ t('admin.users.departmentLabel') }} <span aria-hidden="true">*</span></span>
    <select
      :value="modelValue.department_id"
      required
      :disabled="!canManageUsers"
      :aria-invalid="Boolean(fieldErrors.department_id)"
      data-testid="user-select-department"
      @change="onSelectString('department_id', $event)"
    >
      <option v-for="d in departments" :key="d.id" :value="d.id">
        {{ pick(d, 'name') }}
      </option>
    </select>
    <span v-if="fieldErrors.department_id" class="field-error" role="alert">
      {{ fieldErrors.department_id }}
    </span>
  </label>

  <label class="field">
    <span>{{ t('admin.users.tierLabel') }}</span>
    <select
      :value="modelValue.department_tier"
      :disabled="!canManageUsers"
      data-testid="user-select-tier"
      @change="onTierChange"
    >
      <option value="employee">{{ t('security.tierEmployee') }}</option>
      <option value="manager">{{ t('security.tierManager') }}</option>
      <option value="department_head">{{ t('security.tierDepartmentHead') }}</option>
    </select>
  </label>

  <label class="field">
    <span>{{ t('admin.users.reportsToLabel') }}</span>
    <select
      :value="modelValue.reports_to_id"
      :disabled="!canManageUsers"
      @change="onSelectString('reports_to_id', $event)"
    >
      <option value="">{{ t('admin.none') }}</option>
      <option v-for="cand in reportsToCandidates" :key="cand.id" :value="cand.id">
        {{ pick(cand, 'display_name') }}
      </option>
    </select>
  </label>

  <label class="checkbox-field">
    <input
      :checked="modelValue.is_finance_approver"
      type="checkbox"
      :disabled="!canManageUsers"
      @change="onCheckboxChange('is_finance_approver', $event)"
    />
    <span>{{ t('admin.users.financeApproverLabel') }}</span>
  </label>

  <label v-if="isEditing" class="checkbox-field">
    <input
      :checked="modelValue.is_active"
      type="checkbox"
      :disabled="!canManageUsers"
      @change="onCheckboxChange('is_active', $event)"
    />
    <span>{{ t('admin.users.activeLabel') }}</span>
  </label>

  <fieldset v-if="canManageRbac && roles.length > 0" class="perm-fieldset">
    <legend>{{ t('admin.users.rolesLabel') }}</legend>
    <label v-for="r in roles" :key="r.id" class="checkbox-field">
      <input
        type="checkbox"
        :checked="modelValue.role_ids.includes(r.id)"
        :data-testid="`user-role-checkbox-${r.code}`"
        @change="onRoleToggle(r.id, $event)"
      />
      <span>{{ pick(r, 'name') }} ({{ r.code }})</span>
    </label>
  </fieldset>
</template>

<style scoped>
.field {
  display: grid;
  gap: var(--space-1);
  font-size: var(--font-size-sm);
}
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
.perm-fieldset {
  border: var(--card-border-line);
  border-radius: var(--button-radius);
  padding: var(--space-3);
  display: grid;
  gap: var(--space-2);
}
</style>
