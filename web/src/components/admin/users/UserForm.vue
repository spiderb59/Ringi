<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  AdminDepartmentDetail,
  AdminUserDetail,
  DepartmentTier,
  Locale,
  RoleDetail,
} from '../../../api/client'
import type { UserSavePayload } from '../../../composables/useAdminUsers'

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

const { t, locale } = useI18n()
const showPassword = ref(false)
const fieldErrors = reactive<Record<string, string>>({})
let initialSnapshot = ''

const form = reactive({
  email: '',
  password: '',
  display_name_ja: '',
  display_name_en: '',
  department_id: '',
  department_tier: 'employee' as DepartmentTier,
  reports_to_id: '',
  is_finance_approver: false,
  is_active: true,
  locale: 'ja' as Locale,
  role_ids: [] as string[],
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
  <form
    class="panel form-grid"
    novalidate
    data-testid="user-form"
    @submit.prevent="handleSubmit"
  >
    <p class="required-hint">{{ t('common.requiredHint') }}</p>

    <label class="field">
      <span>{{ t('admin.users.emailLabel') }} <span v-if="!editingUser" aria-hidden="true">*</span></span>
      <input
        v-model="form.email"
        type="email"
        required
        autocomplete="off"
        :disabled="editingUser !== null"
        :aria-invalid="Boolean(fieldErrors.email)"
        data-testid="user-input-email"
      />
      <span v-if="fieldErrors.email" class="field-error" role="alert">{{ fieldErrors.email }}</span>
    </label>

    <label v-if="!editingUser" class="field">
      <span>{{ t('admin.users.passwordLabel') }} <span aria-hidden="true">*</span></span>
      <div class="password-row">
        <input
          v-model="form.password"
          :type="showPassword ? 'text' : 'password'"
          required
          minlength="12"
          autocomplete="new-password"
          :aria-invalid="Boolean(fieldErrors.password)"
          data-testid="user-input-password"
        />
        <button
          type="button"
          class="btn"
          :aria-pressed="showPassword"
          data-testid="user-toggle-password"
          @click="showPassword = !showPassword"
        >
          {{ showPassword ? t('common.hidePassword') : t('common.showPassword') }}
        </button>
      </div>
      <span v-if="fieldErrors.password" class="field-error" role="alert">
        {{ fieldErrors.password }}
      </span>
    </label>

    <label class="field">
      <span>{{ t('admin.users.nameJaLabel') }} <span aria-hidden="true">*</span></span>
      <input
        v-model="form.display_name_ja"
        type="text"
        required
        autocomplete="off"
        :disabled="!canManageUsers"
        :aria-invalid="Boolean(fieldErrors.display_name_ja)"
        data-testid="user-input-name-ja"
      />
      <span v-if="fieldErrors.display_name_ja" class="field-error" role="alert">
        {{ fieldErrors.display_name_ja }}
      </span>
    </label>

    <label class="field">
      <span>{{ t('admin.users.nameEnLabel') }} <span aria-hidden="true">*</span></span>
      <input
        v-model="form.display_name_en"
        type="text"
        required
        autocomplete="off"
        :disabled="!canManageUsers"
        :aria-invalid="Boolean(fieldErrors.display_name_en)"
        data-testid="user-input-name-en"
      />
      <span v-if="fieldErrors.display_name_en" class="field-error" role="alert">
        {{ fieldErrors.display_name_en }}
      </span>
    </label>

    <label class="field">
      <span>{{ t('admin.users.departmentLabel') }} <span aria-hidden="true">*</span></span>
      <select
        v-model="form.department_id"
        required
        :disabled="!canManageUsers"
        :aria-invalid="Boolean(fieldErrors.department_id)"
        data-testid="user-select-department"
      >
        <option v-for="d in departments" :key="d.id" :value="d.id">
          {{ locale === 'ja' ? d.name_ja : d.name_en }}
        </option>
      </select>
      <span v-if="fieldErrors.department_id" class="field-error" role="alert">
        {{ fieldErrors.department_id }}
      </span>
    </label>

    <label class="field">
      <span>{{ t('admin.users.tierLabel') }}</span>
      <select
        v-model="form.department_tier"
        :disabled="!canManageUsers"
        data-testid="user-select-tier"
      >
        <option value="employee">{{ t('security.tierEmployee') }}</option>
        <option value="manager">{{ t('security.tierManager') }}</option>
        <option value="department_head">{{ t('security.tierDepartmentHead') }}</option>
      </select>
    </label>

    <label class="field">
      <span>{{ t('admin.users.reportsToLabel') }}</span>
      <select v-model="form.reports_to_id" :disabled="!canManageUsers">
        <option value="">{{ t('admin.none') }}</option>
        <option v-for="cand in reportsToCandidates" :key="cand.id" :value="cand.id">
          {{ locale === 'ja' ? cand.display_name_ja : cand.display_name_en }}
        </option>
      </select>
    </label>

    <label v-if="!editingUser" class="field">
      <span>{{ t('admin.users.localeLabel') }}</span>
      <select v-model="form.locale">
        <option value="ja">JA</option>
        <option value="en">EN</option>
      </select>
    </label>

    <label class="checkbox-field">
      <input v-model="form.is_finance_approver" type="checkbox" :disabled="!canManageUsers" />
      <span>{{ t('admin.users.financeApproverLabel') }}</span>
    </label>

    <label v-if="editingUser" class="checkbox-field">
      <input v-model="form.is_active" type="checkbox" :disabled="!canManageUsers" />
      <span>{{ t('admin.users.activeLabel') }}</span>
    </label>

    <fieldset v-if="canManageRBAC && roles.length > 0" class="perm-fieldset">
      <legend>{{ t('admin.users.rolesLabel') }}</legend>
      <label v-for="r in roles" :key="r.id" class="checkbox-field">
        <input
          v-model="form.role_ids"
          type="checkbox"
          :value="r.id"
          :data-testid="`user-role-checkbox-${r.code}`"
        />
        <span>{{ locale === 'ja' ? r.name_ja : r.name_en }} ({{ r.code }})</span>
      </label>
    </fieldset>

    <div class="sticky-actions">
      <button type="submit" class="btn btn-primary" :disabled="saving" data-testid="user-submit">
        {{
          saving
            ? t('admin.saving')
            : editingUser
              ? t('admin.save')
              : t('admin.users.createButton')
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
  border: 1px solid var(--card-border);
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
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
}
.password-row {
  display: flex;
  gap: var(--space-2);
}
.password-row input {
  flex: 1;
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
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
  padding: var(--space-3);
  display: grid;
  gap: var(--space-2);
}
.sticky-actions {
  position: sticky;
  bottom: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  padding: var(--space-3) 0 0;
  background: var(--card-bg);
  border-top: 1px solid var(--card-border);
}
.btn {
  min-height: var(--size-control-min-h);
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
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
