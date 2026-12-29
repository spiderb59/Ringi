<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { MetaResponse } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import AppSidebar, { type SidebarNavItem } from './AppSidebar.vue'

const props = defineProps<{
  meta: MetaResponse | null
  status: 'loading' | 'ready' | 'error'
  signingOut: boolean
}>()

const emit = defineEmits<{
  toggleLocale: []
  signOut: []
}>()

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const menuOpen = ref(false)
const menuToggleRef = ref<HTMLButtonElement | null>(null)
const mainRef = ref<HTMLElement | null>(null)

const canManageDepartments = computed(
  () => auth.user?.permissions.includes('departments:manage') ?? false,
)
const canManageUsers = computed(() => {
  const perms = auth.user?.permissions ?? []
  return (
    perms.includes('users:manage') ||
    perms.includes('rbac:manage') ||
    perms.includes('users:manage_2fa')
  )
})
const canManageRoles = computed(() => auth.user?.permissions.includes('rbac:manage') ?? false)
const canManageCatalog = computed(() => auth.user?.permissions.includes('catalog:manage') ?? false)
const canAdminDashboard = computed(
  () => auth.user?.permissions.includes('admin:dashboard') ?? false,
)
const canAuditRead = computed(() => auth.user?.permissions.includes('audit:read') ?? false)
const canAdminDocs = computed(() => auth.user?.permissions.includes('admin:docs') ?? false)
const canActSteps = computed(() => auth.user?.permissions.includes('steps:act_assigned') ?? false)
const canReadOwn = computed(() => auth.user?.permissions.includes('requests:read_own') ?? false)
const canCreateReq = computed(() => auth.user?.permissions.includes('requests:create') ?? false)
const canReadDept = computed(
  () => auth.user?.permissions.includes('requests:read_department_subordinates') ?? false,
)

const workflowItems = computed<SidebarNavItem[]>(() => {
  const items: SidebarNavItem[] = []
  if (canActSteps.value) {
    items.push({
      id: 'pending-dashboard',
      label: t('app.navPending'),
      href: '/pending',
      testId: 'nav-pending',
      active: route.path.startsWith('/pending'),
    })
  }
  if (canReadOwn.value) {
    items.push({
      id: 'requests-my',
      label: t('app.navMyRequests'),
      href: '/requests',
      testId: 'nav-requests-my',
      active: route.path === '/requests',
    })
  }
  if (auth.user) {
    items.push({
      id: 'requests-watched',
      label: t('app.navWatchedRequests'),
      href: '/requests/watched',
      testId: 'nav-requests-watched',
      active: route.path.startsWith('/requests/watched'),
    })
  }
  if (canReadDept.value) {
    items.push({
      id: 'requests-department',
      label: t('app.navDeptRequests'),
      href: '/requests/department',
      testId: 'nav-requests-department',
      active: route.path.startsWith('/requests/department'),
    })
  }
  if (canCreateReq.value) {
    items.push({
      id: 'requests-new',
      label: t('app.navNewRequest'),
      href: '/requests/new',
      testId: 'nav-requests-new',
      active: route.path.startsWith('/requests/new'),
    })
  }
  return items
})

const accountItems = computed<SidebarNavItem[]>(() => [
  {
    id: 'account-security',
    label: t('app.navSecurity'),
    href: '/account/security',
    testId: 'nav-account-security',
    active: route.path.startsWith('/account/security'),
  },
  {
    id: 'account-delegations',
    label: t('app.navDelegations'),
    href: '/account/delegations',
    testId: 'nav-delegations',
    active: route.path.startsWith('/account/delegations'),
  },
])

const adminItems = computed<SidebarNavItem[]>(() => {
  const items: SidebarNavItem[] = []
  if (canManageDepartments.value) {
    items.push({
      id: 'admin-departments',
      label: t('app.navDepartments'),
      href: '/admin/departments',
      testId: 'nav-admin-departments',
      active:
        route.path.startsWith('/admin/departments') &&
        !route.path.startsWith('/admin/departments/tier-labels'),
    })
  }
  if (canManageUsers.value) {
    items.push({
      id: 'admin-users',
      label: t('app.navUsers'),
      href: '/admin/users',
      testId: 'nav-admin-users',
      active: route.path.startsWith('/admin/users'),
    })
  }
  if (canManageRoles.value) {
    items.push({
      id: 'admin-roles',
      label: t('app.navRoles'),
      href: '/admin/roles',
      testId: 'nav-admin-roles',
      active: route.path.startsWith('/admin/roles'),
    })
  }
  if (canManageDepartments.value) {
    items.push({
      id: 'admin-tier-labels',
      label: t('app.navTierLabels'),
      href: '/admin/departments/tier-labels',
      testId: 'nav-admin-tier-labels',
      active: route.path.startsWith('/admin/departments/tier-labels'),
    })
  }
  if (canManageCatalog.value) {
    items.push({
      id: 'admin-request-types',
      label: t('app.navRequestTypes'),
      href: '/admin/request-types',
      testId: 'nav-admin-request-types',
      active: route.path.startsWith('/admin/request-types'),
    })
  }
  if (canAdminDashboard.value) {
    items.push({
      id: 'admin-ops',
      label: t('app.navOps'),
      href: '/admin',
      testId: 'nav-admin-ops',
      active: route.path === '/admin',
    })
  }
  if (canAuditRead.value) {
    items.push({
      id: 'admin-audit',
      label: t('app.navAudit'),
      href: '/admin/audit',
      testId: 'nav-admin-audit',
      active: route.path.startsWith('/admin/audit'),
    })
  }
  if (canAdminDocs.value) {
    items.push({
      id: 'admin-docs',
      label: t('app.navDocs'),
      href: '/admin/docs',
      testId: 'nav-admin-docs',
      active: route.path.startsWith('/admin/docs'),
    })
  }
  return items
})

const statusText = computed(() => {
  if (props.status === 'ready') return t('app.skeletonReady')
  if (props.status === 'error') return t('app.skeletonOffline')
  return t('app.skeletonLoading')
})

const statusDetail = computed(() => {
  if (!props.meta) return ''
  return `${props.meta.environment} · v${props.meta.version}`
})

async function handleNavigate(href: string): Promise<void> {
  menuOpen.value = false
  if (route.path !== href) {
    await router.push(href)
  }
}

function toggleMenu(): void {
  menuOpen.value = !menuOpen.value
}

function closeMenuAndReturnFocus(): void {
  if (!menuOpen.value) return
  menuOpen.value = false
  void nextTick(() => {
    menuToggleRef.value?.focus()
  })
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && menuOpen.value) {
    event.preventDefault()
    closeMenuAndReturnFocus()
  }
}

watch(menuOpen, (isOpen) => {
  if (isOpen) {
    document.addEventListener('keydown', onKeydown)
  } else {
    document.removeEventListener('keydown', onKeydown)
  }
})

watch(
  () => route.path,
  async () => {
    menuOpen.value = false
    await nextTick()
    const heading = mainRef.value?.querySelector('h1')
    if (heading instanceof HTMLElement) {
      heading.setAttribute('tabindex', '-1')
      heading.focus()
    }
  },
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div class="app-layout" data-testid="authenticated-shell">
    <a href="#main-content" class="skip-link">{{ t('app.skipToContent') }}</a>

    <header class="mobile-topbar">
      <span class="mobile-brand">{{ t('app.name') }}</span>
      <button
        ref="menuToggleRef"
        type="button"
        class="menu-toggle"
        :aria-expanded="menuOpen"
        aria-controls="app-sidebar"
        :aria-label="menuOpen ? t('app.closeMenu') : t('app.openMenu')"
        data-testid="nav-toggle"
        @click="toggleMenu"
      >
        <span aria-hidden="true">{{ menuOpen ? '✕' : '☰' }}</span>
      </button>
    </header>

    <div
      v-if="menuOpen"
      class="mobile-backdrop"
      data-testid="nav-backdrop"
      @click="closeMenuAndReturnFocus"
    />

    <div class="sidebar-slot" :class="{ 'sidebar-slot-open': menuOpen }">
      <AppSidebar
        :workflow-items="workflowItems"
        :account-items="accountItems"
        :admin-items="adminItems"
        :user-email="auth.user?.email ?? ''"
        :locale-code="locale.toUpperCase()"
        :signing-out="signingOut"
        :status-text="statusText"
        :status-alert="status === 'error'"
        :status-detail="statusDetail"
        @navigate="handleNavigate"
        @toggle-locale="emit('toggleLocale')"
        @sign-out="emit('signOut')"
      />
    </div>

    <main id="main-content" ref="mainRef" class="content-area">
      <slot />
    </main>
  </div>
</template>

<style scoped>
.app-layout {
  display: flex;
  min-height: 100vh;
}

.skip-link {
  position: absolute;
  left: var(--offset-offscreen);
  top: var(--space-2);
  z-index: var(--z-toast);
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-sm);
  font-weight: 600;
  text-decoration: none;
}

.skip-link:focus {
  left: var(--space-2);
}

.mobile-topbar {
  display: none;
}

.mobile-backdrop {
  display: none;
}

.sidebar-slot {
  flex-shrink: 0;
  width: var(--size-sidebar);
}

.content-area {
  flex: 1;
  min-width: 0;
  max-width: var(--size-content-max);
  padding: var(--space-8) var(--space-6);
}

.content-area :deep(h1:focus) {
  outline: none;
}

@media (max-width: 56.25em) {
  .app-layout {
    flex-direction: column;
  }

  .mobile-topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: var(--space-3) var(--space-4);
    background: var(--color-bg-surface);
    border-bottom: var(--table-border-line);
  }

  .mobile-brand {
    font-family: var(--font-display);
    font-size: var(--font-size-lg);
    font-weight: 700;
    color: var(--color-text-accent);
  }

  .menu-toggle {
    min-width: var(--size-control-min-h);
    min-height: var(--size-control-min-h);
    border: var(--button-border-line);
    border-radius: var(--button-radius);
    background: var(--button-bg);
    color: var(--button-fg);
    font-size: var(--font-size-lg);
    cursor: pointer;
  }

  .mobile-backdrop {
    display: block;
    position: fixed;
    inset: 0;
    z-index: var(--z-drawer);
    background: var(--color-bg-overlay);
  }

  .sidebar-slot {
    display: none;
    position: fixed;
    top: 0;
    left: 0;
    bottom: 0;
    z-index: var(--z-modal);
    overflow-y: auto;
    box-shadow: var(--shadow-elevated);
  }

  .sidebar-slot-open {
    display: block;
  }

  .content-area {
    padding: var(--space-4);
  }
}

@media print {
  .skip-link,
  .mobile-topbar,
  .mobile-backdrop,
  .sidebar-slot {
    display: none;
  }

  .content-area {
    max-width: none;
    padding: 0;
  }
}
</style>
