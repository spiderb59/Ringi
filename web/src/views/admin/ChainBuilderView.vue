<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { WorkflowStepInput } from '../../api/client'
import ChainStepList, {
  type EditableChainStep,
} from '../../components/admin/request-types/ChainStepList.vue'
import { useAdminRequestTypes } from '../../composables/useAdminRequestTypes'
import { useLocalized } from '../../composables/useLocalized'

const { t } = useI18n()
const { pick } = useLocalized()
const route = useRoute()
const router = useRouter()
const {
  activeType,
  steps,
  directory,
  loading,
  loadError,
  formError,
  saving,
  loadChainContext,
  saveSteps,
} = useAdminRequestTypes()

const typeId = computed(() => (typeof route.params.id === 'string' ? route.params.id : ''))
const editableSteps = ref<EditableChainStep[]>([])
let seq = 0

function nextLocalId(): string {
  seq += 1
  return `step-${seq}`
}

function addStep(): void {
  editableSteps.value.push({
    localId: nextLocalId(),
    name_ja: '',
    name_en: '',
    target_kind: 'role',
    target_user_id: '',
    target_role: 'applicant_section_chief',
    min_amount_yen: '',
  })
}

function updateStep(index: number, patch: Partial<EditableChainStep>): void {
  const current = editableSteps.value[index]
  if (!current) return
  editableSteps.value[index] = { ...current, ...patch }
}

function removeStep(index: number): void {
  editableSteps.value.splice(index, 1)
}

function moveStep(index: number, delta: -1 | 1): void {
  const target = index + delta
  if (target < 0 || target >= editableSteps.value.length) return
  const item = editableSteps.value.splice(index, 1)[0]
  if (!item) return
  editableSteps.value.splice(target, 0, item)
}

async function handleSave(): Promise<void> {
  const payload: WorkflowStepInput[] = editableSteps.value.map((st) => {
    const trimmedYen = String(st.min_amount_yen ?? '').trim()
    const minYen = trimmedYen === '' ? null : Number(trimmedYen)
    return {
      name_ja: st.name_ja.trim(),
      name_en: st.name_en.trim(),
      target_kind: st.target_kind,
      target_user_id: st.target_kind === 'user' ? st.target_user_id || null : null,
      target_role: st.target_kind === 'role' ? st.target_role : null,
      min_amount_yen: minYen,
    }
  })
  const ok = await saveSteps(typeId.value, payload)
  if (ok) {
    await router.push('/admin/request-types')
  }
}

onMounted(async () => {
  await loadChainContext(typeId.value)
  editableSteps.value = steps.value.map((st) => ({
    localId: nextLocalId(),
    name_ja: st.name_ja,
    name_en: st.name_en,
    target_kind: st.target_kind,
    target_user_id: st.target_user_id ?? '',
    target_role: st.target_role ?? 'applicant_section_chief',
    min_amount_yen:
      st.min_amount_yen === null || st.min_amount_yen === undefined
        ? ''
        : String(st.min_amount_yen),
  }))
})

const typeDisplayName = computed(() => {
  if (!activeType.value) return ''
  return pick(activeType.value, 'name')
})
</script>

<template>
  <section class="admin-page" data-testid="admin-chain-builder-view">
    <nav class="breadcrumb" :aria-label="t('admin.requestTypes.breadcrumbLabel')">
      <router-link to="/admin/request-types">{{ t('admin.requestTypes.heading') }}</router-link>
      <span aria-hidden="true">/</span>
      <span>{{ t('admin.requestTypes.chainHeading') }}</span>
    </nav>

    <header>
      <h1>{{ t('admin.requestTypes.chainHeading') }}</h1>
      <p v-if="activeType" class="page-subtitle">{{ activeType.code }} — {{ typeDisplayName }}</p>
    </header>

    <div
      v-if="formError"
      class="form-error"
      role="alert"
      aria-live="assertive"
      data-testid="chain-builder-error"
    >
      {{ formError }}
    </div>

    <div v-if="loading" class="state-box" aria-busy="true" aria-live="polite">
      {{ t('admin.requestTypes.loading') }}
    </div>
    <div v-else-if="loadError" class="state-box" role="alert">
      <p>{{ loadError }}</p>
      <router-link to="/admin/request-types">{{ t('admin.requestTypes.backToList') }}</router-link>
    </div>
    <ChainStepList
      v-else
      :steps="editableSteps"
      :directory="directory"
      :saving="saving"
      @add="addStep"
      @update-step="updateStep"
      @remove="removeStep"
      @move="moveStep"
      @save="handleSave"
    />
  </section>
</template>

<style scoped>
.admin-page {
  display: grid;
  gap: var(--space-4);
}
.breadcrumb {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.breadcrumb a {
  color: var(--color-text-accent);
  text-decoration: none;
  font-weight: 600;
}
.breadcrumb a:hover {
  text-decoration: underline;
}
.admin-page h1 {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}
.page-subtitle {
  margin: var(--space-1) 0 0;
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}
.form-error {
  background: var(--badge-bg);
  color: var(--badge-alert-fg);
  border: var(--border-width-thin) solid var(--badge-alert-fg);
  border-radius: var(--button-radius);
  padding: var(--space-3);
  font-size: var(--font-size-sm);
}
.state-box {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
</style>
