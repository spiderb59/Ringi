<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RoleDetail } from '../../../api/client'

defineProps<{
  roles: RoleDetail[]
  deletingId: string | null
}>()

const emit = defineEmits<{
  edit: [role: RoleDetail]
  delete: [roleId: string]
}>()

const { t, locale } = useI18n()
const confirmDeleteId = ref<string | null>(null)

function confirmDelete(roleId: string): void {
  confirmDeleteId.value = null
  emit('delete', roleId)
}
</script>

<template>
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
                @click="emit('edit', role)"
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
                    @click="confirmDelete(role.id)"
                  >
                    {{ deletingId === role.id ? t('admin.deleting') : t('admin.confirmDelete') }}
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
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.muted {
  margin: 0;
  color: var(--color-text-secondary);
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
.row-actions {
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
.btn-danger {
  color: var(--badge-alert-fg);
  border-color: var(--badge-alert-fg);
}
.btn-sm {
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-sm);
}
</style>
