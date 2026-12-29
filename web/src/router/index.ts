import { ref } from 'vue'
import { createRouter, createWebHistory, type Router, type RouterHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useToast } from '../composables/useToast'
import { i18n } from '../i18n'
import {
  landingRoute,
  loginRedirectLocation,
  postLoginLocation,
  sanitizeRedirect,
} from './navigation'
import LoginView from '../views/LoginView.vue'
import TwoFactorView from '../views/TwoFactorView.vue'
import AccountSecurityView from '../views/AccountSecurityView.vue'
import DepartmentsView from '../views/admin/DepartmentsView.vue'
import DepartmentEditView from '../views/admin/DepartmentEditView.vue'
import TierLabelsView from '../views/admin/TierLabelsView.vue'
import UsersView from '../views/admin/UsersView.vue'
import UserEditView from '../views/admin/UserEditView.vue'
import RolesView from '../views/admin/RolesView.vue'
import RoleEditView from '../views/admin/RoleEditView.vue'
import RequestTypesView from '../views/admin/RequestTypesView.vue'
import RequestTypeEditView from '../views/admin/RequestTypeEditView.vue'
import ChainBuilderView from '../views/admin/ChainBuilderView.vue'
import OpsDashboardView from '../views/admin/OpsDashboardView.vue'
import AuditExplorerView from '../views/admin/AuditExplorerView.vue'
import DesignDocsView from '../views/admin/DesignDocsView.vue'
import PendingDashboardView from '../views/PendingDashboardView.vue'
import RequestsListView from '../views/RequestsListView.vue'
import RequestComposeView from '../views/RequestComposeView.vue'
import RequestDetailView from '../views/RequestDetailView.vue'
import RequestPrintView from '../views/RequestPrintView.vue'
import DelegationSettingsView from '../views/DelegationSettingsView.vue'
import NotFoundView from '../views/NotFoundView.vue'

function hasAnyPermission(
  perms: readonly string[] | undefined,
  required: readonly string[],
): boolean {
  if (!perms || required.length === 0) return false
  return required.some((code) => perms.includes(code))
}

export function createAppRouter(history: RouterHistory = createWebHistory()): Router {
  const router = createRouter({
    history,
    routes: [
      {
        path: '/',
        name: 'root',
        redirect: '/account/security',
      },
      {
        path: '/login',
        name: 'login',
        component: LoginView,
        meta: { layout: 'auth', titleKey: 'titles.login' },
      },
      {
        path: '/login/2fa',
        name: 'two-factor',
        component: TwoFactorView,
        meta: { layout: 'auth', titleKey: 'titles.twoFactor' },
      },
      {
        path: '/pending',
        name: 'pending-dashboard',
        component: PendingDashboardView,
        meta: { permissions: ['steps:act_assigned'], titleKey: 'titles.pending' },
      },
      {
        path: '/requests',
        name: 'requests-my',
        component: RequestsListView,
        props: { scope: 'my' },
        meta: { permissions: ['requests:read_own'], titleKey: 'titles.myRequests' },
      },
      {
        path: '/requests/watched',
        name: 'requests-watched',
        component: RequestsListView,
        props: { scope: 'watched' },
        meta: { titleKey: 'titles.watchedRequests' },
      },
      {
        path: '/requests/department',
        name: 'requests-department',
        component: RequestsListView,
        props: { scope: 'department' },
        meta: {
          permissions: ['requests:read_department_subordinates'],
          titleKey: 'titles.deptRequests',
        },
      },
      {
        path: '/requests/new',
        name: 'requests-new',
        component: RequestComposeView,
        meta: { permissions: ['requests:create'], titleKey: 'titles.requestCompose' },
      },
      {
        path: '/requests/:id/edit',
        name: 'requests-edit',
        component: RequestComposeView,
        meta: { permissions: ['requests:create'], titleKey: 'titles.requestCompose' },
      },
      {
        path: '/requests/:id/print',
        name: 'requests-print',
        component: RequestPrintView,
        meta: { titleKey: 'titles.requestPrint' },
      },
      {
        path: '/requests/:id',
        name: 'requests-detail',
        component: RequestDetailView,
        meta: { titleKey: 'titles.requestDetail' },
      },
      {
        path: '/account/delegations',
        name: 'delegations',
        component: DelegationSettingsView,
        meta: { titleKey: 'titles.delegations' },
      },
      {
        path: '/account/security',
        name: 'account-security',
        component: AccountSecurityView,
        meta: { titleKey: 'titles.accountSecurity' },
      },
      {
        path: '/admin',
        name: 'admin-ops',
        component: OpsDashboardView,
        meta: { permissions: ['admin:dashboard'], titleKey: 'titles.opsDashboard' },
      },
      {
        path: '/admin/audit',
        name: 'admin-audit',
        component: AuditExplorerView,
        meta: { permissions: ['audit:read'], titleKey: 'titles.auditExplorer' },
      },
      {
        path: '/admin/docs',
        name: 'admin-docs',
        component: DesignDocsView,
        meta: { permissions: ['admin:docs'], titleKey: 'titles.designDocs' },
      },
      {
        path: '/admin/departments',
        name: 'admin-departments',
        component: DepartmentsView,
        meta: { permissions: ['departments:manage'], titleKey: 'titles.departments' },
      },
      {
        path: '/admin/departments/new',
        name: 'admin-departments-new',
        component: DepartmentEditView,
        meta: { permissions: ['departments:manage'], titleKey: 'titles.departmentEdit' },
      },
      {
        path: '/admin/departments/tier-labels',
        name: 'admin-departments-tier-labels',
        component: TierLabelsView,
        meta: { permissions: ['departments:manage'], titleKey: 'titles.tierLabels' },
      },
      {
        path: '/admin/departments/:id/edit',
        name: 'admin-departments-edit',
        component: DepartmentEditView,
        meta: { permissions: ['departments:manage'], titleKey: 'titles.departmentEdit' },
      },
      {
        path: '/admin/users',
        name: 'admin-users',
        component: UsersView,
        meta: {
          permissions: ['users:manage', 'rbac:manage', 'users:manage_2fa'],
          titleKey: 'titles.users',
        },
      },
      {
        path: '/admin/users/new',
        name: 'admin-users-new',
        component: UserEditView,
        meta: { permissions: ['users:manage'], titleKey: 'titles.userEdit' },
      },
      {
        path: '/admin/users/:id/edit',
        name: 'admin-users-edit',
        component: UserEditView,
        meta: {
          permissions: ['users:manage', 'rbac:manage', 'users:manage_2fa'],
          titleKey: 'titles.userEdit',
        },
      },
      {
        path: '/admin/roles',
        name: 'admin-roles',
        component: RolesView,
        meta: { permissions: ['rbac:manage'], titleKey: 'titles.roles' },
      },
      {
        path: '/admin/roles/new',
        name: 'admin-roles-new',
        component: RoleEditView,
        meta: { permissions: ['rbac:manage'], titleKey: 'titles.roleEdit' },
      },
      {
        path: '/admin/roles/:id/edit',
        name: 'admin-roles-edit',
        component: RoleEditView,
        meta: { permissions: ['rbac:manage'], titleKey: 'titles.roleEdit' },
      },
      {
        path: '/admin/request-types',
        name: 'admin-request-types',
        component: RequestTypesView,
        meta: { permissions: ['catalog:manage'], titleKey: 'titles.requestTypes' },
      },
      {
        path: '/admin/request-types/new',
        name: 'admin-request-types-new',
        component: RequestTypeEditView,
        meta: { permissions: ['catalog:manage'], titleKey: 'titles.requestTypeEdit' },
      },
      {
        path: '/admin/request-types/:id/edit',
        name: 'admin-request-types-edit',
        component: RequestTypeEditView,
        meta: { permissions: ['catalog:manage'], titleKey: 'titles.requestTypeEdit' },
      },
      {
        path: '/admin/request-types/:id/chain',
        name: 'admin-request-types-chain',
        component: ChainBuilderView,
        meta: { permissions: ['catalog:manage'], titleKey: 'titles.chainBuilder' },
      },
      {
        path: '/:pathMatch(.*)*',
        name: 'not-found',
        component: NotFoundView,
        meta: { titleKey: 'titles.notFound' },
      },
    ],
  })

  const routeTransitionCount = ref(0)

  router.beforeEach(async (to) => {
    const auth = useAuthStore()
    if (!auth.initialized) {
      await auth.bootstrap()
    }

    if (auth.phase === 'anonymous') {
      if (to.name !== 'login') {
        return loginRedirectLocation(to)
      }
      return true
    }

    if (auth.phase === 'preauth') {
      if (to.name !== 'two-factor') {
        const safe = sanitizeRedirect(to.query.redirect) ?? sanitizeRedirect(to.fullPath)
        return safe && safe !== '/'
          ? { name: 'two-factor', query: { redirect: safe } }
          : { name: 'two-factor' }
      }
      return true
    }

    // phase === 'authenticated': authenticated users never see login or 2FA screens.
    if (to.name === 'login' || to.name === 'two-factor') {
      return postLoginLocation(to.query.redirect, auth.user)
    }

    if (to.name === 'root') {
      return landingRoute(auth.user)
    }

    const required = to.meta.permissions as readonly string[] | undefined
    if (required && !hasAnyPermission(auth.user?.permissions, required)) {
      useToast().showError(i18n.global.t('errors.accessDenied'))
      return landingRoute(auth.user)
    }
    return true
  })

  router.afterEach(() => {
    routeTransitionCount.value += 1
  })

  return router
}
