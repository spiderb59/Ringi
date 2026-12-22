<script setup lang="ts">
import { reactive, watch } from 'vue'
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
}>()

const { t, locale } = useI18n()

const form = reactive({
  code: '',
  name_ja: '',
  name_en: '',
  description_ja: '',
  description_en: '',
  permissions: [] as string[],
})

function syncForm(role: RoleDetail | null): void {
  if (role) {
    form.code = role.code
    form.name_ja = role.name_ja
    form.name_en = role.name_en
    form.description_ja = role.description_ja
    form.description_en = role.description_en
    form.permissions = [...role.permissions]
    return
  }
  form.code = ''
  form.name_ja = ''
  form.name_en = ''
  form.description_ja = ''
  form.description_en = ''
  form.permissions = []
}

watch(() => props.editingRole, syncForm, { immediate: true })

function handleSubmit(): void {
  const common = {
    name_ja: form.name_ja.trim(),
    name_en: form.name_en.trim(),
    description_ja: form.description_ja.trim(),
    description_en: form.description_en.trim(),
    permissions: [...form.permissions],
  }
  if (props.editingRole) {
    emit('save', { id: props.editingRole.id, data: common })
    return
  }
  emit('save', { id: null, data: { code: form.code.trim(), ...common } })
}
</script>

<template>
  <form class="panel form-grid" data-testid="role-form" @submit.prevent="handleSubmit">
    <h3>{{ editingRole ? t('admin.roles.editHeading') : t('admin.roles.createHeading') }}</h3>
    <label class="field">
      <span>{{ t('admin.roles.codeLabel') }}</span>
      <input
        v-model="form.code"
        type="text"
        required
        autocomplete="off"
        :disabled="editingRole !== null"
        data-testid="role-input-code"
      />
    </label>
    <label class="field">
      <span>{{ t('admin.roles.nameJaLabel') }}</span>
      <input
        v-model="form.name_ja"
        type="text"
        required
        autocomplete="off"
        data-testid="role-input-name-ja"
      />
    </label>
    <label class="field">
      <span>{{ t('admin.roles.nameEnLabel') }}</span>
      <input
        v-model="form.name_en"
        type="text"
        required
        autocomplete="off"
        data-testid="role-input-name-en"
      />
    </label>
    <label class="field">
      <span>{{ t('admin.roles.descJaLabel') }}</span>
      <input v-model="form.description_ja" type="text" autocomplete="off" />
    </label>
    <label class="field">
      <span>{{ t('admin.roles.descEnLabel') }}</span>
      <input v-model="form.description_en" type="text" autocomplete="off" />
    </label>

    <fieldset class="perm-fieldset">
      <legend>{{ t('admin.roles.permissionsLabel') }}</legend>
      <label v-for="perm in permissions" :key="perm.code" class="checkbox-field">
        <input
          v-model="form.permissions"
          type="checkbox"
          :value="perm.code"
          :data-testid="`role-perm-${perm.code}`"
        />
        <span class="mono">{{ perm.code }}</span>
        <span class="muted">
          {{ locale === 'ja' ? perm.description_ja : perm.description_en }}
        </span>
      </label>
    </fieldset>

    <div class="form-actions">
      <button type="submit" class="btn btn-primary" :disabled="saving" data-testid="role-submit">
        {{
          saving
            ? t('admin.saving')
            : editingRole
              ? t('admin.save')
              : t('admin.roles.createButton')
        }}
      </button>
      <button v-if="editingRole" type="button" class="btn" @click="emit('cancel')">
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
.muted {
  margin: 0;
  color: var(--color-text-secondary);
}
.mono {
  font-family: var(--font-mono);
}
.form-grid {
  display: grid;
  gap: var(--space-3);
}
.field {
  display: grid;
  gap: var(--space-1);
}
.field input {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
}
.perm-fieldset {
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
  padding: var(--space-3);
  display: grid;
  gap: var(--space-2);
}
.checkbox-field {
  display: flex;
  flex-wrap: wrap;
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
