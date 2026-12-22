<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PermissionItem, RoleDetail } from '../../../api/client'
import type { RoleSavePayload } from '../../../composables/useAdminRoles'

const props = defineProps<{
  editingRole: RoleDetail | null
  permissions: PermissionItem[]
  saving: boolean
}>()

const emit = defineEmits<{
  save: [payload: RoleSavePayload]
  cancel: []
  dirtyChange: [dirty: boolean]
}>()

const { t, locale } = useI18n()
const permSearch = ref('')
const fieldErrors = reactive<Record<string, string>>({})
let initialSnapshot = ''

const form = reactive({
  code: '',
  name_ja: '',
  name_en: '',
  description_ja: '',
  description_en: '',
  permissions: [] as string[],
})

function snapshot(): string {
  return JSON.stringify({ ...form, permissions: [...form.permissions].sort() })
}

function syncForm(role: RoleDetail | null): void {
  if (role) {
    form.code = role.code
    form.name_ja = role.name_ja
    form.name_en = role.name_en
    form.description_ja = role.description_ja
    form.description_en = role.description_en
    form.permissions = [...role.permissions]
  } else {
    form.code = ''
    form.name_ja = ''
    form.name_en = ''
    form.description_ja = ''
    form.description_en = ''
    form.permissions = []
  }
  Object.keys(fieldErrors).forEach((k) => delete fieldErrors[k])
  initialSnapshot = snapshot()
  emit('dirtyChange', false)
}

watch(() => props.editingRole, syncForm, { immediate: true })
watch(form, () => emit('dirtyChange', snapshot() !== initialSnapshot), { deep: true })

interface PermissionGroup {
  prefix: string
  items: PermissionItem[]
}

const groupedPermissions = computed<PermissionGroup[]>(() => {
  const q = permSearch.value.trim().toLowerCase()
  const map = new Map<string, PermissionItem[]>()
  for (const perm of props.permissions) {
    const desc = (locale.value === 'ja' ? perm.description_ja : perm.description_en).toLowerCase()
    if (q && !perm.code.toLowerCase().includes(q) && !desc.includes(q)) continue
    const prefix = perm.code.split(':')[0] || 'other'
    const bucket = map.get(prefix)
    if (bucket) bucket.push(perm)
    else map.set(prefix, [perm])
  }
  return Array.from(map.entries())
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([prefix, items]) => ({ prefix, items }))
})

function groupSelectedCount(group: PermissionGroup): number {
  return group.items.filter((p) => form.permissions.includes(p.code)).length
}

function isGroupAllSelected(group: PermissionGroup): boolean {
  return group.items.length > 0 && groupSelectedCount(group) === group.items.length
}

function isGroupIndeterminate(group: PermissionGroup): boolean {
  const count = groupSelectedCount(group)
  return count > 0 && count < group.items.length
}

function toggleGroup(group: PermissionGroup): void {
  const codes = group.items.map((p) => p.code)
  if (isGroupAllSelected(group)) {
    form.permissions = form.permissions.filter((c) => !codes.includes(c))
  } else {
    const merged = new Set([...form.permissions, ...codes])
    form.permissions = Array.from(merged)
  }
}

function validate(): boolean {
  Object.keys(fieldErrors).forEach((k) => delete fieldErrors[k])
  if (!props.editingRole && !form.code.trim()) {
    fieldErrors.code = t('admin.roles.codeRequired')
  }
  if (!form.name_ja.trim()) {
    fieldErrors.name_ja = t('admin.roles.nameJaRequired')
  }
  if (!form.name_en.trim()) {
    fieldErrors.name_en = t('admin.roles.nameEnRequired')
  }
  return Object.keys(fieldErrors).length === 0
}

function handleSubmit(): void {
  if (!validate()) return
  const common = {
    name_ja: form.name_ja.trim(),
    name_en: form.name_en.trim(),
    description_ja: form.description_ja.trim(),
    description_en: form.description_en.trim(),
    permissions: [...form.permissions],
  }
  if (props.editingRole) {
    emit('save', { id: props.editingRole.id, code: props.editingRole.code, data: common })
    return
  }
  emit('save', { id: null, data: { code: form.code.trim(), ...common } })
}
</script>

<template>
  <form
    class="panel form-grid"
    novalidate
    data-testid="role-form"
    @submit.prevent="handleSubmit"
  >
    <p class="required-hint">{{ t('common.requiredHint') }}</p>

    <label class="field">
      <span>
        {{ t('admin.roles.codeLabel') }}
        <span v-if="!editingRole" aria-hidden="true">*</span>
      </span>
      <input
        v-model="form.code"
        type="text"
        required
        autocomplete="off"
        :disabled="editingRole !== null"
        :aria-invalid="Boolean(fieldErrors.code)"
        data-testid="role-input-code"
      />
      <span v-if="fieldErrors.code" class="field-error" role="alert">{{ fieldErrors.code }}</span>
    </label>

    <label class="field">
      <span>{{ t('admin.roles.nameJaLabel') }} <span aria-hidden="true">*</span></span>
      <input
        v-model="form.name_ja"
        type="text"
        required
        autocomplete="off"
        :aria-invalid="Boolean(fieldErrors.name_ja)"
        data-testid="role-input-name-ja"
      />
      <span v-if="fieldErrors.name_ja" class="field-error" role="alert">
        {{ fieldErrors.name_ja }}
      </span>
    </label>

    <label class="field">
      <span>{{ t('admin.roles.nameEnLabel') }} <span aria-hidden="true">*</span></span>
      <input
        v-model="form.name_en"
        type="text"
        required
        autocomplete="off"
        :aria-invalid="Boolean(fieldErrors.name_en)"
        data-testid="role-input-name-en"
      />
      <span v-if="fieldErrors.name_en" class="field-error" role="alert">
        {{ fieldErrors.name_en }}
      </span>
    </label>

    <label class="field">
      <span>{{ t('admin.roles.descJaLabel') }}</span>
      <input v-model="form.description_ja" type="text" autocomplete="off" />
    </label>

    <label class="field">
      <span>{{ t('admin.roles.descEnLabel') }}</span>
      <input v-model="form.description_en" type="text" autocomplete="off" />
    </label>

    <section class="matrix-section" data-testid="role-permission-matrix">
      <div class="matrix-header">
        <div>
          <h2 class="matrix-title">{{ t('admin.roles.permissionsLabel') }}</h2>
          <p class="matrix-count" data-testid="role-selected-count">
            {{ t('admin.roles.selectedCount', { count: form.permissions.length }) }}
          </p>
        </div>
        <label class="perm-search">
          <span class="sr-only">{{ t('admin.roles.permSearchLabel') }}</span>
          <input
            v-model="permSearch"
            type="search"
            autocomplete="off"
            :placeholder="t('admin.roles.permSearchLabel')"
            data-testid="role-perm-search"
          />
        </label>
      </div>

      <div class="matrix-groups">
        <fieldset
          v-for="group in groupedPermissions"
          :key="group.prefix"
          class="group-box"
          :data-testid="`role-perm-group-${group.prefix}`"
        >
          <legend class="group-legend">
            <label class="group-toggle">
              <input
                type="checkbox"
                :checked="isGroupAllSelected(group)"
                :indeterminate="isGroupIndeterminate(group)"
                :aria-label="t('admin.roles.selectAllGroup', { group: group.prefix })"
                :data-testid="`role-perm-group-toggle-${group.prefix}`"
                @change="toggleGroup(group)"
              />
              <span class="group-name">{{ group.prefix }}</span>
              <span class="group-count">
                {{ groupSelectedCount(group) }}/{{ group.items.length }}
              </span>
            </label>
          </legend>

          <div class="group-items">
            <label v-for="perm in group.items" :key="perm.code" class="checkbox-field">
              <input
                v-model="form.permissions"
                type="checkbox"
                :value="perm.code"
                :data-testid="`role-perm-${perm.code}`"
              />
              <span class="mono perm-code">{{ perm.code }}</span>
              <span class="muted">
                {{ locale === 'ja' ? perm.description_ja : perm.description_en }}
              </span>
            </label>
          </div>
        </fieldset>
      </div>
    </section>

    <div class="sticky-actions">
      <button type="submit" class="btn btn-primary" :disabled="saving" data-testid="role-submit">
        {{
          saving
            ? t('admin.saving')
            : editingRole
              ? t('admin.save')
              : t('admin.roles.createButton')
        }}
      </button>
      <button type="button" class="btn" data-testid="role-cancel" @click="emit('cancel')">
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
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
}
.muted {
  color: var(--color-text-muted);
  font-size: var(--font-size-xs);
}
.mono {
  font-family: var(--font-mono);
}
.form-grid {
  display: grid;
  gap: var(--space-4);
}
.field {
  display: grid;
  gap: var(--space-1);
  max-width: var(--size-form-max);
  font-size: var(--font-size-sm);
}
.field input,
.perm-search input {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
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
.matrix-section {
  display: grid;
  gap: var(--space-3);
  border-top: 1px solid var(--card-border);
  padding-top: var(--space-4);
}
.matrix-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
}
.matrix-title {
  margin: 0;
  font-size: var(--font-size-base);
  color: var(--color-text-accent);
}
.matrix-count {
  margin: var(--space-1) 0 0;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.matrix-groups {
  display: grid;
  gap: var(--space-3);
}
.group-box {
  border: 1px solid var(--card-border);
  border-radius: var(--radius-md);
  padding: var(--space-3);
  margin: 0;
}
.group-legend {
  padding: 0 var(--space-2);
}
.group-toggle {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  cursor: pointer;
}
.group-name {
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  font-weight: 700;
  text-transform: uppercase;
  color: var(--color-text-accent);
}
.group-count {
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.group-items {
  display: grid;
  gap: var(--space-2);
  margin-top: var(--space-2);
}
.checkbox-field {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--font-size-sm);
}
.perm-code {
  font-size: var(--font-size-xs);
  color: var(--color-text-primary);
}
.sticky-actions {
  position: sticky;
  bottom: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  padding-top: var(--space-3);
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
