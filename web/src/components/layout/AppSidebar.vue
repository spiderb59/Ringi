<script setup lang="ts">
import { useI18n } from 'vue-i18n'

export interface SidebarNavItem {
  id: string
  label: string
  href: string
  testId?: string
  active: boolean
}

defineProps<{
  workflowItems?: readonly SidebarNavItem[]
  accountItems: readonly SidebarNavItem[]
  adminItems: readonly SidebarNavItem[]
  userEmail: string
  localeCode: string
  signingOut: boolean
  statusText: string
  statusAlert: boolean
  statusDetail: string
}>()

const emit = defineEmits<{
  navigate: [href: string]
  toggleLocale: []
  signOut: []
}>()

const { t } = useI18n()
</script>

<template>
  <aside id="app-sidebar" class="sidebar" data-testid="app-sidebar">
    <div class="sidebar-brand">
      <span class="brand-title">{{ t('app.name') }}</span>
      <span class="brand-subtitle">{{ t('app.subtitle') }}</span>
    </div>

    <nav class="sidebar-nav" :aria-label="t('app.primaryNavLabel')">
      <div
        v-if="workflowItems && workflowItems.length > 0"
        class="nav-section"
        data-testid="nav-workflow-section"
      >
        <p class="nav-section-title">{{ t('app.navWorkflowSection') }}</p>
        <a
          v-for="item in workflowItems"
          :key="item.id"
          :href="item.href"
          class="nav-link"
          :class="{ 'nav-link-active': item.active }"
          :aria-current="item.active ? 'page' : undefined"
          :data-testid="item.testId"
          @click.left.exact.prevent="emit('navigate', item.href)"
        >
          {{ item.label }}
        </a>
      </div>

      <div class="nav-section">
        <p class="nav-section-title">{{ t('app.navAccountSection') }}</p>
        <a
          v-for="item in accountItems"
          :key="item.id"
          :href="item.href"
          class="nav-link"
          :class="{ 'nav-link-active': item.active }"
          :aria-current="item.active ? 'page' : undefined"
          :data-testid="item.testId"
          @click.left.exact.prevent="emit('navigate', item.href)"
        >
          {{ item.label }}
        </a>
      </div>

      <div v-if="adminItems.length > 0" class="nav-section" data-testid="nav-admin-section">
        <p class="nav-section-title">{{ t('app.navAdminSection') }}</p>
        <a
          v-for="item in adminItems"
          :key="item.id"
          :href="item.href"
          class="nav-link"
          :class="{ 'nav-link-active': item.active }"
          :aria-current="item.active ? 'page' : undefined"
          :data-testid="item.testId"
          @click.left.exact.prevent="emit('navigate', item.href)"
        >
          {{ item.label }}
        </a>
      </div>
    </nav>

    <div class="sidebar-footer">
      <p class="user-email" data-testid="sidebar-user-email">{{ userEmail }}</p>
      <div class="footer-actions">
        <button
          type="button"
          class="footer-btn locale-btn"
          data-testid="locale-toggle"
          @click="emit('toggleLocale')"
        >
          {{ t('app.localeLabel') }}: {{ localeCode }}
        </button>
        <button
          type="button"
          class="footer-btn"
          :disabled="signingOut"
          data-testid="signout-button"
          @click="emit('signOut')"
        >
          {{ signingOut ? t('app.signingOut') : t('app.signOut') }}
        </button>
      </div>
      <p
        class="status-line"
        :class="{ 'status-line-alert': statusAlert }"
        aria-live="polite"
        data-testid="sidebar-status-line"
      >
        <span aria-hidden="true">{{ statusAlert ? '▲' : '●' }}</span>
        {{ statusText }}<span v-if="statusDetail"> · {{ statusDetail }}</span>
      </p>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  display: flex;
  flex-direction: column;
  width: var(--size-sidebar);
  min-height: 100%;
  background: var(--color-bg-surface);
  border-right: var(--table-border-line);
  padding: var(--space-6) var(--space-4);
  gap: var(--space-6);
}

.sidebar-brand {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  padding-bottom: var(--space-4);
  border-bottom: var(--table-border-line);
}

.brand-title {
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  font-weight: 700;
  color: var(--color-text-accent);
}

.brand-subtitle {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
  flex: 1;
}

.nav-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.nav-section-title {
  margin: 0 0 var(--space-1);
  padding: 0 var(--space-2);
  font-size: var(--font-size-xs);
  font-weight: 700;
  letter-spacing: var(--tracking-caps);
  text-transform: uppercase;
  color: var(--color-text-muted);
}

.nav-link {
  display: block;
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius-sm);
  color: var(--color-text-primary);
  font-size: var(--font-size-sm);
  font-weight: 500;
  text-decoration: none;
}

.nav-link:hover {
  background: var(--color-bg-subtle);
}

.nav-link-active {
  background: var(--color-bg-subtle);
  color: var(--color-text-accent);
  font-weight: 700;
}

.nav-link:focus-visible {
  outline: var(--border-width-thick) solid var(--color-focus-ring);
  outline-offset: var(--border-width-thick);
}

.sidebar-footer {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  padding-top: var(--space-4);
  border-top: var(--table-border-line);
}

.user-email {
  margin: 0;
  font-size: var(--font-size-xs);
  font-family: var(--font-mono);
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}

.footer-actions {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.footer-btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  background: var(--button-bg);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  color: var(--button-fg);
  font-family: var(--font-ui);
  font-size: var(--font-size-xs);
  font-weight: 600;
  cursor: pointer;
  text-align: center;
}

.locale-btn {
  font-family: var(--font-mono);
}

.footer-btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}

.footer-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.status-line {
  margin: 0;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--color-status-ok);
}

.status-line-alert {
  color: var(--color-status-alert);
}
</style>
