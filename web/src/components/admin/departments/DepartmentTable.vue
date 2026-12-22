<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminDepartmentDetail } from '../../../api/client'

defineProps<{
  departments: AdminDepartmentDetail[]
  deletingId: string | null
}>()

const emit = defineEmits<{
  edit: [dept: AdminDepartmentDetail]
  delete: [deptId: string]
}>()

const { t } = useI18n()
const confirmDeleteId = ref<string | null>(null)

function confirmDelete(deptId: string): void {
  confirmDeleteId.value = null
  emit('delete', deptId)
}
</script>

<template>
  <div class="panel">
    <p v-if="departments.length === 0" class="muted">{{ t('admin.departments.empty') }}</p>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>{{ t('admin.departments.codeLabel') }}</th>
            <th>{{ t('admin.departments.nameJaLabel') }}</th>
            <th>{{ t('admin.departments.nameEnLabel') }}</th>
            <th>{{ t('admin.departments.memberCountLabel') }}</th>
            <th>{{ t('admin.departments.headsCountLabel') }}</th>
            <th>{{ t('admin.active') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="dept in departments" :key="dept.id" :data-testid="`dept-row-${dept.code}`">
            <td class="mono">{{ dept.code }}</td>
            <td>{{ dept.name_ja }}</td>
            <td>{{ dept.name_en }}</td>
            <td>{{ dept.member_count }}</td>
            <td>{{ dept.department_heads?.length ?? 0 }}</td>
            <td>
              <span class="status-pill" :class="{ 'status-pill-inactive': !dept.is_active }">
                {{ dept.is_active ? t('admin.active') : t('admin.inactive') }}
              </span>
            </td>
            <td class="row-actions">
              <button
                type="button"
                class="btn btn-sm"
                :data-testid="`dept-edit-${dept.code}`"
                @click="emit('edit', dept)"
              >
                {{ t('admin.edit') }}
              </button>
              <template v-if="confirmDeleteId === dept.id">
                <button
                  type="button"
                  class="btn btn-sm btn-danger"
                  :disabled="deletingId === dept.id"
                  :data-testid="`dept-confirm-delete-${dept.code}`"
                  @click="confirmDelete(dept.id)"
                >
                  {{ deletingId === dept.id ? t('admin.deleting') : t('admin.confirmDelete') }}
                </button>
                <button type="button" class="btn btn-sm" @click="confirmDeleteId = null">
                  {{ t('admin.cancel') }}
                </button>
              </template>
              <button
                v-else
                type="button"
                class="btn btn-sm"
                :data-testid="`dept-delete-${dept.code}`"
                @click="confirmDeleteId = dept.id"
              >
                {{ t('admin.delete') }}
              </button>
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
.row-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}
.status-pill {
  display: inline-block;
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-sm);
}
.status-pill-inactive {
  color: var(--badge-alert-fg);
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
