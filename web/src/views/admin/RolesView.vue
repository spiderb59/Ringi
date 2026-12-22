<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ApiClientError,
  getActiveApiClient,
  type PermissionItem,
  type RoleDetail,
} from '../../api/client'

const { t, locale } = useI18n()

const roles = ref<RoleDetail[]>([])
const permissions = ref<PermissionItem[]>([])
const loading = ref(true)
const loadError = ref<string | null>(null)
const notice = ref<string | null>(null)
const actionError = ref<string | null>(null)
const saving = ref(false)
const editingId = ref<string | null>(null)
const editingIsSystem = ref(false)
const confirmDeleteId = ref<string | null>(null)
const deletingId = ref<string | null>(null)

const form = reactive({
  code: '',
  name_ja: '',
  name_en: '',
  description_ja: '',
  description_en: '',
  permissions: [] as string[],
})

function errorMessage(err: unknown, fallbackKey: string): string {
  if (err instanceof ApiClientError) {
    return err.message
  }
  return t(fallbackKey)
}

function resetForm(): void {
  editingId.value = null
  editingIsSystem.value = false
  form.code = ''
  form.name_ja = ''
  form.name_en = ''
  form.description_ja = ''
  form.description_en = ''
  form.permissions = []
}

function startEdit(role: RoleDetail): void {
  editingId.value = role.id
  editingIsSystem.value = role.is_system
  form.code = role.code
  form.name_ja = role.name_ja
  form.name_en = role.name_en
  form.description_ja = role.description_ja
  form.description_en = role.description_en
  form.permissions = [...role.permissions]
  actionError.value = null
  notice.value = null
}

async function loadAll(): Promise<void> {
  loading.value = true
  loadError.value = null
  try {
    const client = getActiveApiClient()
    const [roleRes, permRes] = await Promise.all([client.listRoles(), client.listPermissions()])
    roles.value = roleRes.roles
    permissions.value = permRes.permissions
  } catch (err) {
    loadError.value = errorMessage(err, 'admin.roles.loadError')
  } finally {
    loading.value = false
  }
}

async function handleSave(): Promise<void> {
  saving.value = true
  actionError.value = null
  notice.value = null
  try {
    const client = getActiveApiClient()
    const common = {
      name_ja: form.name_ja.trim(),
      name_en: form.name_en.trim(),
      description_ja: form.description_ja.trim(),
      description_en: form.description_en.trim(),
      permissions: [...form.permissions],
    }
    if (editingId.value) {
      await client.updateRole(editingId.value, common)
      notice.value = t('admin.roles.updatedNotice')
    } else {
      await client.createRole({
        code: form.code.trim(),
        ...common,
      })
      notice.value = t('admin.roles.createdNotice')
    }
    resetForm()
    await loadAll()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.roles.saveError')
  } finally {
    saving.value = false
  }
}

async function handleDelete(roleId: string): Promise<void> {
  deletingId.value = roleId
  actionError.value = null
  notice.value = null
  try {
    await getActiveApiClient().deleteRole(roleId)
    confirmDeleteId.value = null
    if (editingId.value === roleId) resetForm()
    notice.value = t('admin.roles.deletedNotice')
    await loadAll()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.roles.deleteError')
  } finally {
    deletingId.value = null
  }
}

onMounted(loadAll)
</script>

<template>
  <section class="admin-view" data-testid="admin-roles-view">
    <header class="view-header">
      <h2>{{ t('admin.roles.heading') }}</h2>
      <p class="view-description">{{ t('admin.roles.description') }}</p>
    </header>

    <div v-if="notice" class="notice-banner" role="status" data-testid="roles-notice">
      {{ notice }}
    </div>
    <div v-if="actionError" class="error-banner" role="alert" data-testid="roles-error">
      {{ actionError }}
    </div>

    <div v-if="loading" class="panel" aria-live="polite">{{ t('admin.loading') }}</div>
    <div v-else-if="loadError" class="panel" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="btn" @click="loadAll">{{ t('admin.retry') }}</button>
    </div>
    <template v-else>
      <div class="panel">
        <p v-if="roles.length === 0" class="muted">{{ t('admin.roles.empty') }}</p>
        <div v-else class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th>{{ t('admin.roles.codeLabel') }}</th>
                <th>{{ t('admin.roles.nameJaLabel') }}</th>
                <th>{{ t('admin.roles.usersCountLabel') }}</th>
                <th>{{ t('admin.roles.permissionsLabel') }}</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="role in roles" :key="role.id" :data-testid="`role-row-${role.code}`">
                <td>
                  <span class="mono">{{ role.code }}</span>
                  <span class="type-badge">
                    {{ role.is_system ? t('admin.roles.systemBadge') : t('admin.roles.customBadge') }}
                  </span>
                </td>
                <td>{{ locale === 'ja' ? role.name_ja : role.name_en }}</td>
                <td>{{ role.user_count }}</td>
                <td class="perm-list">{{ role.permissions.join(', ') || t('admin.none') }}</td>
                <td class="row-actions">
                  <button
                    type="button"
                    class="btn btn-sm"
                    :data-testid="`role-edit-${role.code}`"
                    @click="startEdit(role)"
                  >
                    {{ t('admin.edit') }}
                  </button>
                  <template v-if="!role.is_system">
                    <template v-if="confirmDeleteId === role.id">
                      <button
                        type="button"
                        class="btn btn-sm btn-danger"
                        :disabled="deletingId === role.id"
                        :data-testid="`role-confirm-delete-${role.code}`"
                        @click="handleDelete(role.id)"
                      >
                        {{
                          deletingId === role.id ? t('admin.deleting') : t('admin.confirmDelete')
                        }}
                      </button>
                      <button type="button" class="btn btn-sm" @click="confirmDeleteId = null">
                        {{ t('admin.cancel') }}
                      </button>
                    </template>
                    <button
                      v-else
                      type="button"
                      class="btn btn-sm"
                      :data-testid="`role-delete-${role.code}`"
                      @click="confirmDeleteId = role.id"
                    >
                      {{ t('admin.delete') }}
                    </button>
                  </template>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <form class="panel form-grid" data-testid="role-form" @submit.prevent="handleSave">
        <h3>{{ editingId ? t('admin.roles.editHeading') : t('admin.roles.createHeading') }}</h3>
        <label class="field">
          <span>{{ t('admin.roles.codeLabel') }}</span>
          <input
            v-model="form.code"
            type="text"
            required
            autocomplete="off"
            :disabled="editingId !== null || editingIsSystem"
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
          <button
            type="submit"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="role-submit"
          >
            {{
              saving ? t('admin.saving') : editingId ? t('admin.save') : t('admin.roles.createButton')
            }}
          </button>
          <button v-if="editingId" type="button" class="btn" @click="resetForm">
            {{ t('admin.cancel') }}
          </button>
        </div>
      </form>
    </template>
  </section>
</template>

<style scoped>
.admin-view {
  display: grid;
  gap: var(--space-4);
}
.view-header h2,
.panel h3 {
  margin: 0 0 var(--space-1);
}
.view-description,
.muted {
  margin: 0;
  color: var(--color-text-secondary);
}
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.notice-banner {
  background: var(--badge-bg);
  color: var(--badge-fg);
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
  padding: var(--space-3);
}
.error-banner {
  background: var(--badge-bg);
  color: var(--badge-alert-fg);
  border: 1px solid var(--badge-alert-fg);
  border-radius: var(--button-radius);
  padding: var(--space-3);
}
.table-wrap {
  overflow-x: auto;
}
.data-table {
  width: 100%;
  border-collapse: collapse;
}
.data-table th,
.data-table td {
  text-align: left;
  padding: var(--space-2) var(--space-3);
  border-bottom: 1px solid var(--card-border);
}
.mono {
  font-family: var(--font-mono);
}
.type-badge {
  display: inline-block;
  margin-left: var(--space-2);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  font-size: var(--font-size-sm);
}
.perm-list {
  font-family: var(--font-mono);
  font-size: var(--font-size-sm);
}
.row-actions,
.form-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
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
.btn-danger {
  color: var(--badge-alert-fg);
  border-color: var(--badge-alert-fg);
}
.btn-sm {
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-sm);
}
</style>
