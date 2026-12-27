<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  onBeforeRouteLeave,
  RouterLink,
  useRoute,
  useRouter,
  type RouteLocationNormalized,
} from 'vue-router'
import type { AdminDepartmentDetail } from '../../api/client'
import DepartmentForm from '../../components/admin/departments/DepartmentForm.vue'
import ConfirmDialog from '../../components/ui/ConfirmDialog.vue'
import {
  useAdminDepartments,
  type DepartmentSavePayload,
} from '../../composables/useAdminDepartments'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const admin = useAdminDepartments()

const deptId = computed(() => (typeof route.params.id === 'string' ? route.params.id : null))
const isEdit = computed(() => deptId.value !== null)
const editingDept = ref<AdminDepartmentDetail | null>(null)
const notFound = ref(false)
const dirty = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref<RouteLocationNormalized | null>(null)

async function load(): Promise<void> {
  notFound.value = false
  if (deptId.value) {
    const found = await admin.loadFormContext(deptId.value)
    editingDept.value = found
    if (!admin.loadError.value && !found) notFound.value = true
  } else {
    editingDept.value = null
    await admin.loadFormContext()
  }
}

async function handleSave(payload: DepartmentSavePayload): Promise<void> {
  if (await admin.saveDepartment(payload)) {
    allowLeave.value = true
    dirty.value = false
    await router.push({ name: 'admin-departments' })
  }
}

function handleCancel(): void {
  void router.push({ name: 'admin-departments' })
}

onBeforeRouteLeave((to) => {
  if (allowLeave.value || !dirty.value) return true
  leaveTarget.value = to
  return false
})

async function confirmLeave(): Promise<void> {
  const target = leaveTarget.value
  leaveTarget.value = null
  allowLeave.value = true
  dirty.value = false
  if (target) await router.push(target.fullPath)
}

onMounted(load)
</script>

<template>
  <section class="admin-view" data-testid="admin-department-edit-view">
    <nav class="breadcrumbs" :aria-label="t('common.breadcrumb')">
      <RouterLink :to="{ name: 'admin-departments' }" class="crumb-link">
        {{ t('app.navDepartments') }}
      </RouterLink>
      <span aria-hidden="true">/</span>
      <span>
        {{
          isEdit
            ? (editingDept?.code ?? t('admin.departments.editTitle'))
            : t('admin.departments.newButton')
        }}
      </span>
    </nav>

    <header class="view-header">
      <h1>
        {{
          isEdit ? t('admin.departments.editHeading') : t('admin.departments.createHeading')
        }}
      </h1>
    </header>

    <div
      v-if="admin.formError.value"
      class="error-banner"
      role="alert"
      aria-live="assertive"
      data-testid="department-form-error"
    >
      {{ admin.formError.value }}
    </div>

    <div v-if="admin.loading.value" class="panel" aria-busy="true" aria-live="polite">
      {{ t('admin.loading') }}
    </div>

    <div v-else-if="admin.loadError.value" class="panel" role="alert">
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="load">{{ t('admin.retry') }}</button>
    </div>

    <div v-else-if="notFound" class="panel" role="alert" data-testid="department-not-found">
      <p>{{ t('admin.departments.notFound') }}</p>
      <RouterLink :to="{ name: 'admin-departments' }" class="btn">
        {{ t('admin.departments.backToList') }}
      </RouterLink>
    </div>

    <DepartmentForm
      v-else
      :editing-department="editingDept"
      :directory="admin.directory.value"
      :saving="admin.saving.value"
      @save="handleSave"
      @cancel="handleCancel"
      @dirty-change="dirty = $event"
    />

    <ConfirmDialog
      :open="leaveTarget !== null"
      :title="t('common.unsavedTitle')"
      :message="t('common.unsavedMessage')"
      :confirm-label="t('common.discardLeave')"
      :cancel-label="t('common.stayHere')"
      tone="danger"
      @confirm="confirmLeave"
      @cancel="leaveTarget = null"
    />
  </section>
</template>

<style scoped>
.admin-view {
  display: grid;
  gap: var(--space-4);
}
.breadcrumbs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.crumb-link {
  color: var(--color-text-accent);
  text-decoration: none;
  font-weight: 600;
}
.crumb-link:hover {
  text-decoration: underline;
}
.view-header h1 {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.error-banner {
  background: var(--badge-bg);
  color: var(--badge-alert-fg);
  border: 1px solid var(--badge-alert-fg);
  border-radius: var(--button-radius);
  padding: var(--space-3);
  font-size: var(--font-size-sm);
}
.btn {
  display: inline-block;
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  text-decoration: none;
  cursor: pointer;
}
</style>
