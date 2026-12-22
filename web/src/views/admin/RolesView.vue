<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RoleDetail } from '../../api/client'
import RoleForm from '../../components/admin/roles/RoleForm.vue'
import RoleTable from '../../components/admin/roles/RoleTable.vue'
import { useAdminRoles, type RoleSavePayload } from '../../composables/useAdminRoles'

const { t } = useI18n()
const admin = useAdminRoles()
const editingRole = ref<RoleDetail | null>(null)

async function handleSave(payload: RoleSavePayload): Promise<void> {
  if (await admin.saveRole(payload)) {
    editingRole.value = null
  }
}

async function handleDelete(roleId: string): Promise<void> {
  if ((await admin.deleteRole(roleId)) && editingRole.value?.id === roleId) {
    editingRole.value = null
  }
}

onMounted(admin.loadAll)
</script>

<template>
  <section class="admin-view" data-testid="admin-roles-view">
    <header class="view-header">
      <h2>{{ t('admin.roles.heading') }}</h2>
      <p class="view-description">{{ t('admin.roles.description') }}</p>
    </header>

    <div
      v-if="admin.notice.value"
      class="notice-banner"
      role="status"
      aria-live="polite"
      data-testid="roles-notice"
    >
      {{ admin.notice.value }}
    </div>
    <div
      v-if="admin.actionError.value"
      class="error-banner"
      role="alert"
      aria-live="assertive"
      data-testid="roles-error"
    >
      {{ admin.actionError.value }}
    </div>

    <div v-if="admin.loading.value" class="panel" aria-live="polite">{{ t('admin.loading') }}</div>
    <div v-else-if="admin.loadError.value" class="panel" role="alert">
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="admin.loadAll">{{ t('admin.retry') }}</button>
    </div>
    <template v-else>
      <RoleTable
        :roles="admin.roles.value"
        :deleting-id="admin.deletingId.value"
        @edit="editingRole = $event"
        @delete="handleDelete"
      />
      <RoleForm
        :editing-role="editingRole"
        :permissions="admin.permissions.value"
        :saving="admin.saving.value"
        @save="handleSave"
        @cancel="editingRole = null"
      />
    </template>
  </section>
</template>

<style scoped>
.admin-view {
  display: grid;
  gap: var(--space-4);
}
.view-header h2 {
  margin: 0 0 var(--space-1);
}
.view-description {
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
.btn {
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
}
</style>
