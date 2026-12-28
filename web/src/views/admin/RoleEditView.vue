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
import type { RoleDetail } from '../../api/client'
import RoleForm from '../../components/admin/roles/RoleForm.vue'
import ConfirmDialog from '../../components/ui/ConfirmDialog.vue'
import { useAdminRoles, type RoleSavePayload } from '../../composables/useAdminRoles'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const admin = useAdminRoles()

const roleId = computed(() => (typeof route.params.id === 'string' ? route.params.id : null))
const isEdit = computed(() => roleId.value !== null)
const editingRole = ref<RoleDetail | null>(null)
const notFound = ref(false)
const dirty = ref(false)
const allowLeave = ref(false)
const leaveTarget = ref<RouteLocationNormalized | null>(null)

async function load(): Promise<void> {
  notFound.value = false
  if (roleId.value) {
    const found = await admin.loadFormContext(roleId.value)
    editingRole.value = found
    if (!admin.loadError.value && !found) notFound.value = true
  } else {
    editingRole.value = null
    await admin.loadFormContext()
  }
}

async function handleSave(payload: RoleSavePayload): Promise<void> {
  if (await admin.saveRole(payload)) {
    allowLeave.value = true
    dirty.value = false
    await router.push({ name: 'admin-roles' })
  }
}

function handleCancel(): void {
  void router.push({ name: 'admin-roles' })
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
  <section class="admin-view" data-testid="admin-role-edit-view">
    <nav class="breadcrumbs" :aria-label="t('common.breadcrumb')">
      <RouterLink :to="{ name: 'admin-roles' }" class="crumb-link">
        {{ t('app.navRoles') }}
      </RouterLink>
      <span aria-hidden="true">/</span>
      <span>
        {{
          isEdit ? (editingRole?.code ?? t('admin.roles.editTitle')) : t('admin.roles.newButton')
        }}
      </span>
    </nav>

    <header class="view-header">
      <h1>{{ isEdit ? t('admin.roles.editHeading') : t('admin.roles.createHeading') }}</h1>
    </header>

    <div
      v-if="admin.formError.value"
      class="error-banner"
      role="alert"
      aria-live="assertive"
      data-testid="role-form-error"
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

    <div v-else-if="notFound" class="panel" role="alert" data-testid="role-not-found">
      <p>{{ t('admin.roles.notFound') }}</p>
      <RouterLink :to="{ name: 'admin-roles' }" class="btn">
        {{ t('admin.roles.backToList') }}
      </RouterLink>
    </div>

    <RoleForm
      v-else
      :editing-role="editingRole"
      :permissions="admin.permissions.value"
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
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.error-banner {
  background: var(--badge-bg);
  color: var(--badge-alert-fg);
  border: var(--border-width-thin) solid var(--badge-alert-fg);
  border-radius: var(--button-radius);
  padding: var(--space-3);
  font-size: var(--font-size-sm);
}
.btn {
  display: inline-block;
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  text-decoration: none;
  cursor: pointer;
}
</style>
