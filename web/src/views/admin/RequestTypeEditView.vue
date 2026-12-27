<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import RequestTypeForm from '../../components/admin/request-types/RequestTypeForm.vue'
import {
  useAdminRequestTypes,
  type RequestTypeSavePayload,
} from '../../composables/useAdminRequestTypes'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { activeType, loading, loadError, formError, saving, loadDetail, saveRequestType } =
  useAdminRequestTypes()

const typeId = computed(() => (typeof route.params.id === 'string' ? route.params.id : null))
const isEdit = computed(() => typeId.value !== null)

async function handleSave(payload: RequestTypeSavePayload): Promise<void> {
  const ok = await saveRequestType(payload)
  if (ok) {
    await router.push('/admin/request-types')
  }
}

onMounted(async () => {
  if (typeId.value) {
    await loadDetail(typeId.value)
  }
})
</script>

<template>
  <section class="admin-page" data-testid="admin-request-type-edit-view">
    <nav class="breadcrumb" :aria-label="t('admin.requestTypes.breadcrumbLabel')">
      <router-link to="/admin/request-types">{{ t('admin.requestTypes.heading') }}</router-link>
      <span aria-hidden="true">/</span>
      <span>{{
        isEdit ? t('admin.requestTypes.editHeading') : t('admin.requestTypes.createHeading')
      }}</span>
    </nav>

    <h1>
      {{ isEdit ? t('admin.requestTypes.editHeading') : t('admin.requestTypes.createHeading') }}
    </h1>

    <div v-if="isEdit && loading" class="state-box" aria-busy="true">
      {{ t('admin.requestTypes.loading') }}
    </div>
    <div v-else-if="isEdit && loadError" class="state-box" data-testid="request-type-not-found">
      <p>{{ loadError }}</p>
      <router-link to="/admin/request-types">{{ t('admin.requestTypes.backToList') }}</router-link>
    </div>
    <RequestTypeForm
      v-else
      :existing="isEdit ? activeType : null"
      :saving="saving"
      :error="formError"
      @save="handleSave"
      @cancel="router.push('/admin/request-types')"
    />
  </section>
</template>

<style scoped>
.admin-page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.breadcrumb {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.admin-page h1 {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-2xl);
  color: var(--color-text-accent);
}

.state-box {
  padding: var(--space-6);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  background: var(--card-bg);
}
</style>
