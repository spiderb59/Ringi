import { ref } from 'vue'
import { createRouter, createWebHistory, type Router, type RouterHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import LoginView from '../views/LoginView.vue'
import TwoFactorView from '../views/TwoFactorView.vue'
import AccountSecurityView from '../views/AccountSecurityView.vue'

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
      },
      {
        path: '/login/2fa',
        name: 'two-factor',
        component: TwoFactorView,
      },
      {
        path: '/account/security',
        name: 'account-security',
        component: AccountSecurityView,
      },
      {
        path: '/:pathMatch(.*)*',
        name: 'not-found',
        redirect: '/account/security',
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
        return { name: 'login' }
      }
      return true
    }

    if (auth.phase === 'preauth') {
      if (to.name !== 'two-factor') {
        return { name: 'two-factor' }
      }
      return true
    }

    // phase === 'authenticated': authenticated users never see login or 2FA screens.
    if (to.name === 'login' || to.name === 'two-factor') {
      return { name: 'account-security' }
    }
    return true
  })

  router.afterEach(() => {
    routeTransitionCount.value += 1
  })

  return router
}
