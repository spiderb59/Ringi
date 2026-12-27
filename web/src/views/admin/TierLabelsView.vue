<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import TierLabelsForm from '../../components/admin/departments/TierLabelsForm.vue'
import { useAdminDepartments } from '../../composables/useAdminDepartments'

const { t } = useI18n()
const admin = useAdminDepartments()

onMounted(admin.loadTierLabels)
</script>

<template>
  <section class="admin-view" data-testid="admin-tier-labels-view">
    <nav class="breadcrumbs" :aria-label="t('common.breadcrumb')">
      <RouterLink :to="{ name: 'admin-departments' }" class="crumb-link">
        {{ t('app.navDepartments') }}
      </RouterLink>
      <span aria-hidden="true">/</span>
      <span>{{ t('app.navTierLabels') }}</span>
    </nav>

    <header class="view-header">
      <h1>{{ t('app.navTierLabels') }}</h1>
    </header>

    <div v-if="admin.loading.value" class="panel" aria-busy="true" aria-live="polite">
      {{ t('admin.loading') }}
    </div>

    <div v-else-if="admin.loadError.value" class="panel" role="alert">
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="admin.loadTierLabels">
        {{ t('admin.retry') }}
      </button>
    </div>

    <TierLabelsForm
      v-else-if="admin.tierLabels.value"
      :tier-labels="admin.tierLabels.value"
      :saving="admin.savingTierLabels.value"
      :error="admin.tierLabelsError.value"
      :notice="admin.tierLabelsNotice.value"
      @save="admin.saveTierLabels"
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
.btn {
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
}
</style>
