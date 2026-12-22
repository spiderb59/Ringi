<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  DepartmentTier,
  TierLabelsResponse,
  UpdateTierLabelsRequest,
} from '../../../api/client'

const props = defineProps<{
  tierLabels: TierLabelsResponse
  saving: boolean
  error: string | null
  notice: string | null
}>()

const emit = defineEmits<{
  save: [payload: UpdateTierLabelsRequest]
}>()

const { t } = useI18n()

const tiers: DepartmentTier[] = ['employee', 'manager', 'department_head']

const draft = reactive<Record<DepartmentTier, { ja: string; en: string }>>({
  employee: { ja: '', en: '' },
  manager: { ja: '', en: '' },
  department_head: { ja: '', en: '' },
})

function syncDraftFromProps(): void {
  for (const tier of tiers) {
    draft[tier].ja = props.tierLabels[tier].label.ja
    draft[tier].en = props.tierLabels[tier].label.en
  }
}

watch(() => props.tierLabels, syncDraftFromProps, { immediate: true, deep: true })

function tierKeyLabel(tier: DepartmentTier): string {
  if (tier === 'employee') return t('security.tierEmployee')
  if (tier === 'manager') return t('security.tierManager')
  return t('security.tierDepartmentHead')
}

function resetTierToDefault(tier: DepartmentTier): void {
  draft[tier].ja = props.tierLabels[tier].default.ja
  draft[tier].en = props.tierLabels[tier].default.en
}

const isDirty = computed(() =>
  tiers.some((tier) => {
    const cur = props.tierLabels[tier].label
    return draft[tier].ja.trim() !== cur.ja || draft[tier].en.trim() !== cur.en
  }),
)

function buildPayload(): UpdateTierLabelsRequest {
  const payload: UpdateTierLabelsRequest = {
    version: props.tierLabels.version,
  }
  for (const tier of tiers) {
    const def = props.tierLabels[tier].default
    const jaTrim = draft[tier].ja.trim()
    const enTrim = draft[tier].en.trim()
    const jaDiff = jaTrim !== def.ja ? jaTrim : ''
    const enDiff = enTrim !== def.en ? enTrim : ''
    if (jaDiff !== '' || enDiff !== '') {
      payload[tier] = { ja: jaDiff, en: enDiff }
    }
  }
  return payload
}

function handleSubmit(): void {
  if (!isDirty.value || props.saving) return
  emit('save', buildPayload())
}
</script>

<template>
  <form class="panel form-grid" data-testid="tier-labels-form" @submit.prevent="handleSubmit">
    <h3>{{ t('admin.departments.tierLabelsHeading') }}</h3>
    <p class="view-description">{{ t('admin.departments.tierLabelsDescription') }}</p>

    <div
      v-if="notice"
      class="notice-banner"
      role="status"
      aria-live="polite"
      data-testid="tier-labels-notice"
    >
      {{ notice }}
    </div>
    <div
      v-if="error"
      class="error-banner"
      role="alert"
      aria-live="assertive"
      data-testid="tier-labels-error"
    >
      {{ error }}
    </div>

    <div v-for="tier in tiers" :key="tier" class="tier-row" :data-testid="`tier-row-${tier}`">
      <div class="tier-header">
        <div class="tier-title-group">
          <strong class="tier-title">{{ tierKeyLabel(tier) }}</strong>
          <span
            v-if="tierLabels[tier].overridden"
            class="override-badge"
            :data-testid="`tier-overridden-${tier}`"
          >
            {{ t('admin.departments.tierOverriddenBadge') }}
          </span>
        </div>
        <button
          type="button"
          class="btn btn-sm"
          :disabled="saving"
          :aria-label="t('admin.departments.tierResetAriaLabel', { tier: tierKeyLabel(tier) })"
          :data-testid="`tier-reset-${tier}`"
          @click="resetTierToDefault(tier)"
        >
          {{ t('admin.departments.tierResetButton') }}
        </button>
      </div>

      <label class="field">
        <span>{{ t('admin.departments.tierJaLabel') }}</span>
        <input
          v-model="draft[tier].ja"
          type="text"
          maxlength="40"
          autocomplete="off"
          :data-testid="`tier-input-${tier}-ja`"
        />
        <span class="helper-text" :data-testid="`tier-default-${tier}-ja`">
          {{ t('admin.departments.tierDefaultHelper', { value: tierLabels[tier].default.ja }) }}
        </span>
      </label>

      <label class="field">
        <span>{{ t('admin.departments.tierEnLabel') }}</span>
        <input
          v-model="draft[tier].en"
          type="text"
          maxlength="40"
          autocomplete="off"
          :data-testid="`tier-input-${tier}-en`"
        />
        <span class="helper-text" :data-testid="`tier-default-${tier}-en`">
          {{ t('admin.departments.tierDefaultHelper', { value: tierLabels[tier].default.en }) }}
        </span>
      </label>
    </div>

    <div class="form-actions">
      <button
        type="submit"
        class="btn btn-primary"
        :disabled="!isDirty || saving"
        data-testid="tier-labels-submit"
      >
        {{ saving ? t('admin.saving') : t('admin.departments.saveTierLabelsButton') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.form-grid {
  display: grid;
  gap: var(--space-3);
}
.panel h3 {
  margin: 0 0 var(--space-1);
}
.view-description,
.helper-text {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
}
.notice-banner {
  background: var(--badge-bg);
  color: var(--badge-fg);
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
  padding: var(--space-3);
}
.error-banner {
  background: var(--badge-bg);
  color: var(--badge-alert-fg);
  border: 1px solid var(--badge-alert-fg);
  border-radius: var(--button-radius);
  padding: var(--space-3);
}
.tier-row {
  display: grid;
  gap: var(--space-2);
  padding: var(--space-3);
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
}
.tier-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-2);
}
.tier-title-group {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}
.override-badge {
  display: inline-block;
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-sm);
}
.field {
  display: grid;
  gap: var(--space-1);
}
.field input {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
}
.form-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}
.btn {
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
}
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}
.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
}
.btn-sm {
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-sm);
}
</style>
