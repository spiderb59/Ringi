<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { AdminUserDetail, DepartmentTier } from '../../api/client'
import UserFilterBar from '../../components/admin/users/UserFilterBar.vue'
import UserTable from '../../components/admin/users/UserTable.vue'
import ConfirmDialog from '../../components/ui/ConfirmDialog.vue'
import PaginationBar from '../../components/ui/PaginationBar.vue'
import {
  isUserSort,
  useAdminUsers,
  type UserFilterState,
  type UserSort,
} from '../../composables/useAdminUsers'

type ConfirmKind = 'revoke' | 'reset' | 'deactivate'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const admin = useAdminUsers()

const pendingConfirm = ref<{ user: AdminUserDetail; kind: ConfirmKind } | null>(null)

function parseDepartmentTier(raw: string): '' | DepartmentTier {
  if (raw === 'employee' || raw === 'manager' || raw === 'department_head') return raw
  return ''
}

function parseUserStatus(raw: string): '' | 'active' | 'inactive' {
  if (raw === 'active' || raw === 'inactive') return raw
  return ''
}

function readQueryState() {
  const q = route.query
  const rawLimit = Number.parseInt(String(q.limit ?? '20'), 10)
  const rawOffset = Number.parseInt(String(q.offset ?? '0'), 10)
  const sort: UserSort = isUserSort(q.sort) ? q.sort : 'email'
  return {
    search: typeof q.search === 'string' ? q.search : '',
    department_id: typeof q.department_id === 'string' ? q.department_id : '',
    department_tier: parseDepartmentTier(String(q.department_tier ?? '')),
    status: parseUserStatus(String(q.status ?? '')),
    sort,
    limit: Number.isFinite(rawLimit) && rawLimit > 0 ? Math.min(rawLimit, 100) : 20,
    offset: Number.isFinite(rawOffset) && rawOffset >= 0 ? rawOffset : 0,
  }
}

async function syncUrl(next: {
  search: string
  department_id: string
  department_tier: '' | DepartmentTier
  status: '' | 'active' | 'inactive'
  sort: UserSort
  limit: number
  offset: number
}): Promise<void> {
  const query: Record<string, string> = {}
  if (next.search.trim()) query.search = next.search.trim()
  if (next.department_id) query.department_id = next.department_id
  if (next.department_tier) query.department_tier = next.department_tier
  if (next.status) query.status = next.status
  if (next.sort !== 'email') query.sort = next.sort
  if (next.limit !== 20) query.limit = String(next.limit)
  if (next.offset > 0) query.offset = String(next.offset)
  await router.replace({ query })
}

const hasFilters = computed(() => {
  const f = admin.activeFilters.value
  return Boolean(f.search.trim() || f.department_id || f.department_tier || f.status)
})

const confirmTitle = computed(() => {
  if (!pendingConfirm.value) return ''
  if (pendingConfirm.value.kind === 'revoke') return t('admin.users.confirmRevokeTitle')
  if (pendingConfirm.value.kind === 'reset') return t('admin.users.confirmResetTitle')
  return t('admin.users.confirmDeactivateTitle')
})

const confirmMessage = computed(() => {
  if (!pendingConfirm.value) return ''
  const email = pendingConfirm.value.user.email
  if (pendingConfirm.value.kind === 'revoke') {
    return t('admin.users.confirmRevokeMessage', { email })
  }
  if (pendingConfirm.value.kind === 'reset') {
    return t('admin.users.confirmResetMessage', { email })
  }
  return t('admin.users.confirmDeactivateMessage', { email })
})

const confirmLabel = computed(() => {
  if (!pendingConfirm.value) return ''
  if (pendingConfirm.value.kind === 'revoke') return t('admin.users.revokeSessionsButton')
  if (pendingConfirm.value.kind === 'reset') return t('admin.users.resetPasskeysButton')
  return t('admin.users.deactivateButton')
})

const confirmTestId = computed(() => {
  if (!pendingConfirm.value) return 'confirm-dialog-confirm'
  const { kind, user } = pendingConfirm.value
  if (kind === 'revoke') return `user-confirm-revoke-sessions-${user.email}`
  if (kind === 'reset') return `user-confirm-reset-passkeys-${user.email}`
  return `user-confirm-deactivate-${user.email}`
})

const cancelTestId = computed(() => {
  if (!pendingConfirm.value) return 'confirm-dialog-cancel'
  const { kind, user } = pendingConfirm.value
  if (kind === 'revoke') return `user-cancel-revoke-sessions-${user.email}`
  if (kind === 'reset') return `user-cancel-reset-passkeys-${user.email}`
  return `user-cancel-deactivate-${user.email}`
})

async function handleApplyFilters(filters: UserFilterState): Promise<void> {
  await syncUrl({
    ...filters,
    sort: admin.sort.value,
    limit: admin.limit.value,
    offset: 0,
  })
}

async function handleClearFilters(): Promise<void> {
  await syncUrl({
    search: '',
    department_id: '',
    department_tier: '',
    status: '',
    sort: admin.sort.value,
    limit: admin.limit.value,
    offset: 0,
  })
}

async function handleSort(nextSort: UserSort): Promise<void> {
  await syncUrl({
    ...admin.activeFilters.value,
    sort: nextSort,
    limit: admin.limit.value,
    offset: 0,
  })
}

async function handlePageChange(page: number): Promise<void> {
  await syncUrl({
    ...admin.activeFilters.value,
    sort: admin.sort.value,
    limit: admin.limit.value,
    offset: (page - 1) * admin.limit.value,
  })
}

async function handleLimitChange(nextLimit: number): Promise<void> {
  await syncUrl({
    ...admin.activeFilters.value,
    sort: admin.sort.value,
    limit: nextLimit,
    offset: 0,
  })
}

async function handleConfirm(): Promise<void> {
  const target = pendingConfirm.value
  if (!target) return
  pendingConfirm.value = null
  if (target.kind === 'revoke') await admin.revokeSessions(target.user.id)
  else if (target.kind === 'reset') await admin.resetPasskeys(target.user.id)
  else await admin.deactivateUser(target.user.id, target.user.email)
}

function goNew(): void {
  void router.push({ name: 'admin-users-new' })
}

function goEdit(user: AdminUserDetail): void {
  void router.push({ name: 'admin-users-edit', params: { id: user.id } })
}

watch(
  () => route.query,
  () => {
    void admin.loadPage(readQueryState())
  },
)

onMounted(() => {
  void admin.loadPage(readQueryState())
})
</script>

<template>
  <section class="admin-view" data-testid="admin-users-view">
    <header class="view-header">
      <div>
        <h1>{{ t('admin.users.heading') }}</h1>
        <p class="view-description">{{ t('admin.users.description') }}</p>
      </div>
      <button
        v-if="admin.canManageUsers.value"
        type="button"
        class="btn btn-primary"
        data-testid="user-new-button"
        @click="goNew"
      >
        {{ t('admin.users.newButton') }}
      </button>
    </header>

    <UserFilterBar
      :departments="admin.departments.value"
      :model-value="admin.activeFilters.value"
      @apply="handleApplyFilters"
    />

    <div
      v-if="admin.loading.value"
      class="panel skeleton"
      aria-busy="true"
      aria-live="polite"
      data-testid="users-loading"
    >
      <div class="skeleton-row" />
      <div class="skeleton-row" />
      <div class="skeleton-row" />
    </div>

    <div v-else-if="admin.loadError.value" class="panel" role="alert" data-testid="users-error">
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="admin.loadPage(readQueryState())">
        {{ t('admin.retry') }}
      </button>
    </div>

    <template v-else>
      <UserTable
        :users="admin.users.value"
        :departments="admin.departments.value"
        :sort="admin.sort.value"
        :busy-user-id="admin.busyUserId.value"
        :can-manage-users="admin.canManageUsers.value"
        :can-manage2-f-a="admin.canManage2FA.value"
        :has-filters="hasFilters"
        @edit="goEdit"
        @revoke-sessions="pendingConfirm = { user: $event, kind: 'revoke' }"
        @reset-passkeys="pendingConfirm = { user: $event, kind: 'reset' }"
        @deactivate="pendingConfirm = { user: $event, kind: 'deactivate' }"
        @sort="handleSort"
        @clear-filters="handleClearFilters"
        @create-new="goNew"
      />

      <PaginationBar
        :total="admin.total.value"
        :limit="admin.limit.value"
        :offset="admin.offset.value"
        @update:page="handlePageChange"
        @update:limit="handleLimitChange"
      />
    </template>

    <ConfirmDialog
      :open="pendingConfirm !== null"
      :title="confirmTitle"
      :message="confirmMessage"
      :confirm-label="confirmLabel"
      :confirm-test-id="confirmTestId"
      :cancel-test-id="cancelTestId"
      tone="danger"
      :busy="pendingConfirm !== null && admin.busyUserId.value === pendingConfirm.user.id"
      @confirm="handleConfirm"
      @cancel="pendingConfirm = null"
    />
  </section>
</template>

<style scoped>
.admin-view {
  display: grid;
  gap: var(--space-4);
}
.view-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
}
.view-header > div {
  min-width: 0;
}
.view-header .btn {
  flex-shrink: 0;
  white-space: nowrap;
}
.view-header h1 {
  margin: 0 0 var(--space-1);
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}
.view-description {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}
.panel {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.skeleton {
  display: grid;
  gap: var(--space-3);
}
.skeleton-row {
  height: var(--space-8);
  border-radius: var(--radius-sm);
  background: var(--color-bg-subtle);
}
.btn {
  min-height: var(--size-control-min-h);
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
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
</style>
