<script setup lang="ts">
import { computed, onMounted, ref, watch, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, RouterView, useRouter } from 'vue-router'
import {
  BASE_DOCUMENT_TITLE,
  fetchSystemMeta,
  formatDocumentTitle,
  isQAEnvironment,
  type Locale,
  type MetaResponse,
} from './api/client'
import { useAuthStore } from './stores/auth'

const { t, locale } = useI18n()
const router = useRouter()
const auth = useAuthStore()

const meta = ref<MetaResponse | null>(null)
const status = ref<'loading' | 'ready' | 'error'>('loading')
const signingOut = ref(false)

const isQA = computed(() => isQAEnvironment(meta.value))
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

watchEffect(() => {
  if (typeof document !== 'undefined') {
    document.title = formatDocumentTitle(BASE_DOCUMENT_TITLE, meta.value)
  }
})

watch(
  () => auth.user?.locale,
  (userLocale) => {
    if (userLocale === 'ja' || userLocale === 'en') {
      locale.value = userLocale
    }
  },
  { immediate: true },
)

async function toggleLocale(): Promise<void> {
  const nextLocale: Locale = locale.value === 'ja' ? 'en' : 'ja'
  locale.value = nextLocale
  if (auth.isAuthenticated) {
    try {
      await auth.updateLocale(nextLocale)
    } catch {
      // UI locale switches immediately even if preference persistence fails transiently.
    }
  }
}

async function handleSignOut(): Promise<void> {
  signingOut.value = true
  try {
    await auth.signOut()
    await router.push({ name: 'login' })
  } finally {
    signingOut.value = false
  }
}

onMounted(async () => {
  try {
    meta.value = await fetchSystemMeta()
    status.value = 'ready'
  } catch {
    status.value = 'error'
  }
})
</script>

<template>
  <div
    v-if="isQA"
    class="qa-banner"
    role="region"
    aria-label="QA Environment"
    data-testid="qa-banner"
  >
    <span class="qa-banner-label"> <span aria-hidden="true">◆</span> QA ENVIRONMENT </span>
    <span class="qa-banner-detail">{{ t('app.qaBannerNotice') }}</span>
  </div>

  <main class="shell">
    <header class="shell-header">
      <div>
        <h1 class="brand-title">{{ t('app.name') }}</h1>
        <p class="brand-subtitle">{{ t('app.subtitle') }}</p>
      </div>

      <div class="header-controls">
        <nav v-if="auth.isAuthenticated" class="shell-nav" aria-label="Primary">
          <RouterLink :to="{ name: 'account-security' }" class="nav-link">
            {{ t('app.navSecurity') }}
          </RouterLink>
          <RouterLink
            v-if="canManageDepartments"
            :to="{ name: 'admin-departments' }"
            class="nav-link"
            data-testid="nav-admin-departments"
          >
            {{ t('app.navDepartments') }}
          </RouterLink>
          <RouterLink
            v-if="canManageUsers"
            :to="{ name: 'admin-users' }"
            class="nav-link"
            data-testid="nav-admin-users"
          >
            {{ t('app.navUsers') }}
          </RouterLink>
          <RouterLink
            v-if="canManageRoles"
            :to="{ name: 'admin-roles' }"
            class="nav-link"
            data-testid="nav-admin-roles"
          >
            {{ t('app.navRoles') }}
          </RouterLink>
        </nav>

        <button type="button" class="locale-btn" data-testid="locale-toggle" @click="toggleLocale">
          {{ t('app.localeLabel') }}: {{ locale.toUpperCase() }}
        </button>

        <button
          v-if="auth.isAuthenticated"
          type="button"
          class="signout-btn"
          :disabled="signingOut"
          data-testid="signout-button"
          @click="handleSignOut"
        >
          {{ signingOut ? t('app.signingOut') : t('app.signOut') }}
        </button>
      </div>
    </header>

    <div v-if="!auth.initialized" class="boot-card" aria-live="polite" data-testid="auth-booting">
      {{ t('app.bootLoading') }}
    </div>
    <RouterView v-else />

    <section class="status-card" aria-live="polite">
      <div class="status-row">
        <span v-if="status === 'ready'" class="status-badge">
          <span aria-hidden="true">●</span> {{ t('app.skeletonReady') }}
        </span>
        <span v-else-if="status === 'error'" class="status-badge status-badge-alert">
          <span aria-hidden="true">▲</span> {{ t('app.skeletonOffline') }}
        </span>
        <span v-else class="status-badge">
          <span aria-hidden="true">◌</span> {{ t('app.skeletonLoading') }}
        </span>
      </div>

      <dl v-if="meta" class="meta-grid">
        <div class="meta-item">
          <dt>{{ t('app.productField') }}</dt>
          <dd>{{ meta.product_name }}</dd>
        </div>
        <div class="meta-item">
          <dt>{{ t('app.environmentField') }}</dt>
          <dd>{{ meta.environment }}</dd>
        </div>
        <div class="meta-item">
          <dt>{{ t('app.versionField') }}</dt>
          <dd>{{ meta.version }}</dd>
        </div>
        <div class="meta-item">
          <dt>{{ t('app.defaultLocaleField') }}</dt>
          <dd>{{ meta.default_locale }}</dd>
        </div>
      </dl>
    </section>
  </main>
</template>

<style scoped>
.qa-banner {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: center;
  gap: var(--space-3);
  background-color: var(--qa-banner-bg);
  color: var(--qa-banner-fg);
  padding: var(--qa-banner-padding-y) var(--qa-banner-padding-x);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
}

.qa-banner-label {
  font-weight: 700;
  letter-spacing: 0.05em;
}

.qa-banner-detail {
  font-family: var(--font-ui);
}

.shell {
  max-width: var(--shell-max-width);
  margin: 0 auto;
  padding: var(--shell-padding-y) var(--shell-padding-x);
}

.shell-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
  border-bottom: 1px solid var(--color-border-default);
  padding-bottom: var(--space-4);
  margin-bottom: var(--space-6);
}

.brand-title {
  margin: 0;
  font-family: var(--font-display);
  color: var(--color-text-accent);
  font-size: var(--font-size-2xl);
}

.brand-subtitle {
  margin: var(--space-1) 0 0;
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}

.header-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3);
}

.shell-nav {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.nav-link {
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--color-text-accent);
  text-decoration: none;
  padding: var(--space-1) var(--space-2);
  border-radius: var(--radius-sm);
}

.nav-link:hover {
  background: var(--color-bg-subtle);
}

.locale-btn,
.signout-btn {
  min-height: var(--size-control-min-h);
  font-size: var(--font-size-sm);
  background: var(--button-bg);
  border: 1px solid var(--button-border);
  color: var(--button-fg);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  cursor: pointer;
}

.locale-btn {
  font-family: var(--font-mono);
}

.signout-btn {
  font-family: var(--font-ui);
  font-weight: 500;
}

.locale-btn:hover,
.signout-btn:hover {
  border-color: var(--button-hover-border);
}

.signout-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.boot-card {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
  margin-bottom: var(--space-6);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.status-card {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.status-row {
  display: flex;
  align-items: center;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  font-family: var(--font-mono);
  font-size: var(--font-size-sm);
  background: var(--badge-bg);
  color: var(--badge-fg);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  font-weight: 500;
}

.status-badge-alert {
  color: var(--badge-alert-fg);
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(var(--space-12), 1fr));
  gap: var(--space-4);
  margin: var(--space-6) 0 0;
  padding-top: var(--space-4);
  border-top: 1px solid var(--color-border-default);
}

.meta-item dt {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  margin-bottom: var(--space-1);
}

.meta-item dd {
  margin: 0;
  font-family: var(--font-mono);
  font-size: var(--font-size-base);
}
</style>
