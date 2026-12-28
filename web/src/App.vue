<script setup lang="ts">
import { computed, onMounted, ref, watch, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterView, useRoute, useRouter } from 'vue-router'
import {
  fetchSystemMeta,
  formatDocumentTitle,
  isQAEnvironment,
  type Locale,
  type MetaResponse,
} from './api/client'
import { readStoredLocale, resolveLocale, writeStoredLocale } from './i18n/locale'
import AuthenticatedShell from './components/layout/AuthenticatedShell.vue'
import CenteredAuthShell from './components/layout/CenteredAuthShell.vue'
import ToastRegion from './components/ui/ToastRegion.vue'
import { useAuthStore } from './stores/auth'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const meta = ref<MetaResponse | null>(null)
const status = ref<'loading' | 'ready' | 'error'>('loading')
const signingOut = ref(false)

const isQA = computed(() => isQAEnvironment(meta.value))
const showAuthenticatedShell = computed(
  () => auth.initialized && auth.isAuthenticated && route.meta.layout !== 'auth',
)

watchEffect(() => {
  if (typeof document !== 'undefined') {
    document.documentElement.lang = locale.value
    const product = meta.value?.product_name || t('app.name')
    const titleKey = typeof route.meta.titleKey === 'string' ? route.meta.titleKey : ''
    const baseTitle = titleKey ? `${t(titleKey)} | ${product}` : product
    document.title = formatDocumentTitle(baseTitle, meta.value)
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
  writeStoredLocale(nextLocale)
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
    locale.value = resolveLocale({
      userLocale: auth.user?.locale,
      storedLocale: readStoredLocale(),
      metaDefaultLocale: meta.value?.default_locale,
      browserLanguages: typeof navigator !== 'undefined' ? navigator.languages : undefined,
    })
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

  <AuthenticatedShell
    v-if="showAuthenticatedShell"
    :meta="meta"
    :status="status"
    :signing-out="signingOut"
    @toggle-locale="toggleLocale"
    @sign-out="handleSignOut"
  >
    <RouterView />
  </AuthenticatedShell>

  <CenteredAuthShell
    v-else
    :meta="meta"
    :status="status"
    :locale-code="locale.toUpperCase()"
    @toggle-locale="toggleLocale"
  >
    <div v-if="!auth.initialized" class="boot-card" aria-live="polite" data-testid="auth-booting">
      {{ t('app.bootLoading') }}
    </div>
    <RouterView v-else />
  </CenteredAuthShell>

  <ToastRegion />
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
  letter-spacing: var(--tracking-wide);
}

.qa-banner-detail {
  font-family: var(--font-ui);
}

.boot-card {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}

@media print {
  .qa-banner {
    display: none;
  }
}
</style>
