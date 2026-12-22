<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminUserDetail } from '../../api/client'
import UserFilterBar from '../../components/admin/users/UserFilterBar.vue'
import UserForm from '../../components/admin/users/UserForm.vue'
import UserTable from '../../components/admin/users/UserTable.vue'
import { useAdminUsers, type UserSavePayload } from '../../composables/useAdminUsers'

const { t } = useI18n()
const admin = useAdminUsers()
const editingUser = ref<AdminUserDetail | null>(null)

async function handleSave(payload: UserSavePayload): Promise<void> {
  if (await admin.saveUser(payload)) {
    editingUser.value = null
  }
}

onMounted(admin.loadAll)
</script>

<template>
  <section class="admin-view" data-testid="admin-users-view">
    <header class="view-header">
      <h2>{{ t('admin.users.heading') }}</h2>
      <p class="view-description">{{ t('admin.users.description') }}</p>
    </header>

    <div
      v-if="admin.notice.value"
      class="notice-banner"
      role="status"
      aria-live="polite"
      data-testid="users-notice"
    >
      {{ admin.notice.value }}
    </div>
    <div
      v-if="admin.actionError.value"
      class="error-banner"
      role="alert"
      aria-live="assertive"
      data-testid="users-error"
    >
      {{ admin.actionError.value }}
    </div>

    <div v-if="admin.loading.value" class="panel" aria-live="polite">{{ t('admin.loading') }}</div>
    <div v-else-if="admin.loadError.value" class="panel" role="alert">
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="admin.loadAll">{{ t('admin.retry') }}</button>
    </div>
    <template v-else>
      <UserFilterBar :departments="admin.departments.value" @apply="admin.applyFilters" />
      <UserTable
        :users="admin.users.value"
        :departments="admin.departments.value"
        :busy-user-id="admin.busyUserId.value"
        :can-manage-users="admin.canManageUsers.value"
        :can-manage2-f-a="admin.canManage2FA.value"
        @edit="editingUser = $event"
        @revoke-sessions="admin.revokeSessions"
        @reset-passkeys="admin.resetPasskeys"
        @deactivate="admin.deactivateUser"
      />
      <UserForm
        v-if="admin.canManageUsers.value || editingUser"
        :editing-user="editingUser"
        :users="admin.users.value"
        :departments="admin.departments.value"
        :roles="admin.roles.value"
        :saving="admin.saving.value"
        :can-manage-users="admin.canManageUsers.value"
        :can-manage-r-b-a-c="admin.canManageRBAC.value"
        @save="handleSave"
        @cancel="editingUser = null"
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
