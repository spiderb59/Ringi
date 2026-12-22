<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminDepartmentDetail } from '../../api/client'
import DepartmentForm from '../../components/admin/departments/DepartmentForm.vue'
import DepartmentTable from '../../components/admin/departments/DepartmentTable.vue'
import TierLabelsForm from '../../components/admin/departments/TierLabelsForm.vue'
import {
  useAdminDepartments,
  type DepartmentSavePayload,
} from '../../composables/useAdminDepartments'

const { t } = useI18n()
const admin = useAdminDepartments()
const editingDepartment = ref<AdminDepartmentDetail | null>(null)

async function handleSave(payload: DepartmentSavePayload): Promise<void> {
  if (await admin.saveDepartment(payload)) {
    editingDepartment.value = null
  }
}

async function handleDelete(deptId: string): Promise<void> {
  if ((await admin.deleteDepartment(deptId)) && editingDepartment.value?.id === deptId) {
    editingDepartment.value = null
  }
}

onMounted(admin.loadAll)
</script>

<template>
  <section class="admin-view" data-testid="admin-departments-view">
    <header class="view-header">
      <h2>{{ t('admin.departments.heading') }}</h2>
      <p class="view-description">{{ t('admin.departments.description') }}</p>
    </header>

    <div
      v-if="admin.notice.value"
      class="notice-banner"
      role="status"
      aria-live="polite"
      data-testid="departments-notice"
    >
      {{ admin.notice.value }}
    </div>
    <div
      v-if="admin.actionError.value"
      class="error-banner"
      role="alert"
      aria-live="assertive"
      data-testid="departments-error"
    >
      {{ admin.actionError.value }}
    </div>

    <div v-if="admin.loading.value" class="panel" aria-live="polite">{{ t('admin.loading') }}</div>
    <div v-else-if="admin.loadError.value" class="panel" role="alert">
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="admin.loadAll">{{ t('admin.retry') }}</button>
    </div>
    <template v-else>
      <DepartmentTable
        :departments="admin.departments.value"
        :deleting-id="admin.deletingId.value"
        @edit="editingDepartment = $event"
        @delete="handleDelete"
      />
      <DepartmentForm
        :editing-department="editingDepartment"
        :directory="admin.directory.value"
        :saving="admin.saving.value"
        @save="handleSave"
        @cancel="editingDepartment = null"
      />
      <TierLabelsForm
        v-if="admin.tierLabels.value"
        :tier-labels="admin.tierLabels.value"
        :saving="admin.savingTierLabels.value"
        :error="admin.tierLabelsError.value"
        :notice="admin.tierLabelsNotice.value"
        @save="admin.saveTierLabels"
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
