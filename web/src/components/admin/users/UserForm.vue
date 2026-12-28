<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  AdminDepartmentDetail,
  AdminUserDetail,
  DepartmentTier,
  Locale,
  RoleDetail,
} from '../../../api/client'
import type { UserSavePayload } from '../../../composables/useAdminUsers'
import UserCredentialsSection, { type UserCredentialsValue } from './UserCredentialsSection.vue'
import UserOrgRolesSection, { type UserOrgRolesValue } from './UserOrgRolesSection.vue'

const props = defineProps<{
  editingUser: AdminUserDetail | null
  users: AdminUserDetail[]
  departments: AdminDepartmentDetail[]
  roles: RoleDetail[]
  saving: boolean
  canManageUsers: boolean
  canManageRBAC: boolean
}>()

const emit = defineEmits<{
  save: [payload: UserSavePayload]
  cancel: []
  dirtyChange: [dirty: boolean]
}>()

const { t } = useI18n()
const fieldErrors = reactive<Record<string, string>>({})
let initialSnapshot = ''

interface UserFormState {
  email: string
  password: string
  display_name_ja: string
  display_name_en: string
  department_id: string
  department_tier: DepartmentTier
  reports_to_id: string
  is_finance_approver: boolean
  is_active: boolean
  locale: Locale
  role_ids: string[]
}

const form = reactive<UserFormState>({
  email: '',
  password: '',
  display_name_ja: '',
  display_name_en: '',
  department_id: '',
  department_tier: 'employee',
  reports_to_id: '',
  is_finance_approver: false,
  is_active: true,
  locale: 'ja',
  role_ids: [],
})

const credentialsModel = computed<UserCredentialsValue>({
  get: () => ({
    email: form.email,
    password: form.password,
    display_name_ja: form.display_name_ja,
    display_name_en: form.display_name_en,
    locale: form.locale,
  }),
  set: (next) => {
    form.email = next.email
    form.password = next.password
    form.display_name_ja = next.display_name_ja
    form.display_name_en = next.display_name_en
    form.locale = next.locale
  },
})

const orgRolesModel = computed<UserOrgRolesValue>({
  get: () => ({
    department_id: form.department_id,
    department_tier: form.department_tier,
    reports_to_id: form.reports_to_id,
    is_finance_approver: form.is_finance_approver,
    is_active: form.is_active,
    role_ids: form.role_ids,
  }),
  set: (next) => {
    form.department_id = next.department_id
    form.department_tier = next.department_tier
    form.reports_to_id = next.reports_to_id
    form.is_finance_approver = next.is_finance_approver
    form.is_active = next.is_active
    form.role_ids = next.role_ids
  },
})

function snapshot(): string {
  return JSON.stringify({ ...form, role_ids: [...form.role_ids].sort() })
}

function syncForm(u: AdminUserDetail | null): void {
  if (u) {
    form.email = u.email
    form.password = ''
    form.display_name_ja = u.display_name_ja
    form.display_name_en = u.display_name_en
    form.department_id = u.department_id
    form.department_tier = u.department_tier
    form.reports_to_id = u.reports_to_id ?? ''
    form.is_finance_approver = u.is_finance_approver
    form.is_active = u.is_active
    form.locale = u.locale
    form.role_ids = props.roles.filter((r) => u.roles.includes(r.code)).map((r) => r.id)
  } else {
    form.email = ''
    form.password = ''
    form.display_name_ja = ''
    form.display_name_en = ''
    form.department_id = props.departments[0]?.id ?? ''
    form.department_tier = 'employee'
    form.reports_to_id = ''
    form.is_finance_approver = false
    form.is_active = true
    form.locale = 'ja'
    form.role_ids = []
  }
  Object.keys(fieldErrors).forEach((k) => delete fieldErrors[k])
  initialSnapshot = snapshot()
  emit('dirtyChange', false)
}

watch(() => props.editingUser, syncForm, { immediate: true })
watch(
  () => props.departments,
  (depts) => {
    if (!props.editingUser && !form.department_id && depts.length > 0) {
      form.department_id = depts[0].id
      initialSnapshot = snapshot()
    }
  },
  { immediate: true },
)
watch(form, () => emit('dirtyChange', snapshot() !== initialSnapshot), { deep: true })

const reportsToCandidates = computed(() =>
  props.users.filter(
    (u) => u.is_active && u.department_id === form.department_id && u.id !== props.editingUser?.id,
  ),
)

function validate(): boolean {
  Object.keys(fieldErrors).forEach((k) => delete fieldErrors[k])
  if (!props.editingUser) {
    if (!form.email.trim() || !form.email.includes('@')) {
      fieldErrors.email = t('admin.users.emailRequired')
    }
    if (form.password.length < 12) {
      fieldErrors.password = t('admin.users.passwordMinLength')
    }
  }
  if (!form.display_name_ja.trim()) {
    fieldErrors.display_name_ja = t('admin.users.nameJaRequired')
  }
  if (!form.display_name_en.trim()) {
    fieldErrors.display_name_en = t('admin.users.nameEnRequired')
  }
  if (!form.department_id) {
    fieldErrors.department_id = t('admin.users.departmentRequired')
  }
  return Object.keys(fieldErrors).length === 0
}

function handleSubmit(): void {
  if (!validate()) return
  if (props.editingUser) {
    emit('save', {
      id: props.editingUser.id,
      email: props.editingUser.email,
      data: {
        display_name_ja: form.display_name_ja.trim(),
        display_name_en: form.display_name_en.trim(),
        department_id: form.department_id,
        department_tier: form.department_tier,
        reports_to_id: form.reports_to_id || null,
        is_finance_approver: form.is_finance_approver,
        is_active: form.is_active,
      },
      role_ids: [...form.role_ids],
    })
    return
  }
  emit('save', {
    id: null,
    data: {
      email: form.email.trim(),
      password: form.password,
      display_name_ja: form.display_name_ja.trim(),
      display_name_en: form.display_name_en.trim(),
      department_id: form.department_id,
      department_tier: form.department_tier,
      reports_to_id: form.reports_to_id || null,
      is_finance_approver: form.is_finance_approver,
      locale: form.locale,
      role_ids: [...form.role_ids],
    },
  })
}
</script>

<template>
  <form class="panel form-grid" novalidate data-testid="user-form" @submit.prevent="handleSubmit">
    <p class="required-hint">{{ t('common.requiredHint') }}</p>

    <UserCredentialsSection
      v-model="credentialsModel"
      :is-editing="editingUser !== null"
      :can-manage-users="canManageUsers"
      :field-errors="fieldErrors"
    />

    <UserOrgRolesSection
      v-model="orgRolesModel"
      :is-editing="editingUser !== null"
      :departments="departments"
      :reports-to-candidates="reportsToCandidates"
      :roles="roles"
      :can-manage-users="canManageUsers"
      :can-manage-rbac="canManageRBAC"
      :field-errors="fieldErrors"
    />

    <div class="sticky-actions">
      <button type="submit" class="btn btn-primary" :disabled="saving" data-testid="user-submit">
        {{
          saving ? t('admin.saving') : editingUser ? t('admin.save') : t('admin.users.createButton')
        }}
      </button>
      <button type="button" class="btn" data-testid="user-cancel" @click="emit('cancel')">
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
.sticky-actions {
  position: sticky;
  bottom: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  padding: var(--space-3) 0 0;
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
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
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
