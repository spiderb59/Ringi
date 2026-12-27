import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './styles/tokens.css'
import App from './App.vue'
import { bindDefaultUnauthorizedHandler } from './api/client'
import { i18n } from './i18n'
import { createAppRouter } from './router'
import { loginRedirectLocation } from './router/navigation'
import { useAuthStore } from './stores/auth'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)

const router = createAppRouter()
app.use(router)
app.use(i18n)

const auth = useAuthStore(pinia)
bindDefaultUnauthorizedHandler(() => {
  auth.clearSession()
  const current = router.currentRoute.value
  if (current.path !== '/login' && current.path !== '/login/2fa') {
    void router.push(loginRedirectLocation(current))
  }
})

app.mount('#app')
