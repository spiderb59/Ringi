<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { UserDirectoryItem, WorkflowTargetKind, WorkflowTargetRole } from '../../../api/client'
import { useLocalized } from '../../../composables/useLocalized'

export interface EditableChainStep {
  localId: string
  name_ja: string
  name_en: string
  target_kind: WorkflowTargetKind
  target_user_id: string
  target_role: WorkflowTargetRole
  min_amount_yen: string
}

defineProps<{
  steps: readonly EditableChainStep[]
  directory: readonly UserDirectoryItem[]
  saving: boolean
}>()

const emit = defineEmits<{
  add: []
  updateStep: [index: number, patch: Partial<EditableChainStep>]
  remove: [index: number]
  move: [index: number, delta: -1 | 1]
  save: []
}>()

const { t } = useI18n()
const { pick } = useLocalized()

function onTextInput(
  index: number,
  key: 'name_ja' | 'name_en' | 'min_amount_yen',
  event: Event,
): void {
  if (event.target instanceof HTMLInputElement) {
    emit('updateStep', index, { [key]: event.target.value })
  }
}

function onKindChange(index: number, event: Event): void {
  if (event.target instanceof HTMLSelectElement) {
    const val = event.target.value
    if (val === 'role' || val === 'user') {
      emit('updateStep', index, { target_kind: val })
    }
  }
}

function onRoleChange(index: number, event: Event): void {
  if (event.target instanceof HTMLSelectElement) {
    const val = event.target.value
    if (
      val === 'applicant_section_chief' ||
      val === 'applicant_department_head' ||
      val === 'finance_approver'
    ) {
      emit('updateStep', index, { target_role: val })
    }
  }
}

function onUserChange(index: number, event: Event): void {
  if (event.target instanceof HTMLSelectElement) {
    emit('updateStep', index, { target_user_id: event.target.value })
  }
}
</script>

<template>
  <form class="chain-form" data-testid="chain-builder-form" @submit.prevent="emit('save')">
    <div v-if="steps.length === 0" class="empty-state" data-testid="chain-steps-empty">
      {{ t('admin.requestTypes.stepsEmpty') }}
    </div>

    <ol v-else class="step-list" data-testid="chain-step-list">
      <li
        v-for="(step, idx) in steps"
        :key="step.localId"
        class="step-card"
        :data-testid="`chain-step-row-${idx}`"
      >
        <div class="step-header">
          <strong>{{ t('admin.requestTypes.stepHeading', { position: idx + 1 }) }}</strong>
          <div class="step-controls">
            <button
              type="button"
              class="btn-sm"
              :disabled="idx === 0"
              :aria-label="t('admin.requestTypes.moveStepUp', { position: idx + 1 })"
              :data-testid="`chain-step-up-${idx}`"
              @click="emit('move', idx, -1)"
            >
              <span aria-hidden="true">↑</span>
            </button>
            <button
              type="button"
              class="btn-sm"
              :disabled="idx === steps.length - 1"
              :aria-label="t('admin.requestTypes.moveStepDown', { position: idx + 1 })"
              :data-testid="`chain-step-down-${idx}`"
              @click="emit('move', idx, 1)"
            >
              <span aria-hidden="true">↓</span>
            </button>
            <button
              type="button"
              class="btn-sm btn-danger"
              :data-testid="`chain-step-remove-${idx}`"
              @click="emit('remove', idx)"
            >
              {{ t('admin.requestTypes.removeStep') }}
            </button>
          </div>
        </div>

        <div class="field-grid">
          <div class="field">
            <label :for="`step-name-ja-${idx}`">{{ t('admin.requestTypes.stepNameJa') }}</label>
            <input
              :id="`step-name-ja-${idx}`"
              :value="step.name_ja"
              type="text"
              required
              :data-testid="`chain-step-name-ja-${idx}`"
              @input="onTextInput(idx, 'name_ja', $event)"
            />
          </div>
          <div class="field">
            <label :for="`step-name-en-${idx}`">{{ t('admin.requestTypes.stepNameEn') }}</label>
            <input
              :id="`step-name-en-${idx}`"
              :value="step.name_en"
              type="text"
              required
              :data-testid="`chain-step-name-en-${idx}`"
              @input="onTextInput(idx, 'name_en', $event)"
            />
          </div>
          <div class="field">
            <label :for="`step-kind-${idx}`">{{ t('admin.requestTypes.targetKindLabel') }}</label>
            <select
              :id="`step-kind-${idx}`"
              :value="step.target_kind"
              :data-testid="`chain-step-kind-${idx}`"
              @change="onKindChange(idx, $event)"
            >
              <option value="role">{{ t('admin.requestTypes.targetKindRole') }}</option>
              <option value="user">{{ t('admin.requestTypes.targetKindUser') }}</option>
            </select>
          </div>
          <div v-if="step.target_kind === 'role'" class="field">
            <label :for="`step-role-${idx}`">{{ t('admin.requestTypes.targetRoleLabel') }}</label>
            <select
              :id="`step-role-${idx}`"
              :value="step.target_role"
              :data-testid="`chain-step-role-${idx}`"
              @change="onRoleChange(idx, $event)"
            >
              <option value="applicant_section_chief">
                {{ t('admin.requestTypes.role.applicant_section_chief') }}
              </option>
              <option value="applicant_department_head">
                {{ t('admin.requestTypes.role.applicant_department_head') }}
              </option>
              <option value="finance_approver">
                {{ t('admin.requestTypes.role.finance_approver') }}
              </option>
            </select>
          </div>
          <div v-else class="field">
            <label :for="`step-user-${idx}`">{{ t('admin.requestTypes.targetUserLabel') }}</label>
            <select
              :id="`step-user-${idx}`"
              :value="step.target_user_id"
              :data-testid="`chain-step-user-${idx}`"
              @change="onUserChange(idx, $event)"
            >
              <option value="">{{ t('admin.requestTypes.selectUserPlaceholder') }}</option>
              <option v-for="u in directory" :key="u.id" :value="u.id">
                {{ pick(u, 'display_name') }}
              </option>
            </select>
          </div>
          <div class="field">
            <label :for="`step-min-yen-${idx}`">{{ t('admin.requestTypes.minAmountLabel') }}</label>
            <input
              :id="`step-min-yen-${idx}`"
              :value="step.min_amount_yen"
              type="number"
              min="0"
              step="1"
              :placeholder="t('admin.requestTypes.minAmountPlaceholder')"
              :data-testid="`chain-step-min-yen-${idx}`"
              @input="onTextInput(idx, 'min_amount_yen', $event)"
            />
          </div>
        </div>
      </li>
    </ol>

    <div class="chain-footer">
      <button type="button" class="btn-secondary" data-testid="chain-add-step" @click="emit('add')">
        {{ t('admin.requestTypes.addStep') }}
      </button>
      <button type="submit" class="btn-primary" :disabled="saving" data-testid="chain-save">
        {{ saving ? t('admin.requestTypes.savingButton') : t('admin.requestTypes.saveSteps') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.chain-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.empty-state {
  padding: var(--space-6);
  text-align: center;
  border: var(--border-width-thin) dashed var(--card-border);
  border-radius: var(--card-radius);
  color: var(--color-text-muted);
  background: var(--card-bg);
}

.step-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  list-style: none;
  margin: 0;
  padding: 0;
}

.step-card {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  padding: var(--space-4);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  background: var(--card-bg);
}

.step-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.step-controls {
  display: flex;
  gap: var(--space-2);
}

.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-3);
}

@media (max-width: 56.25em) {
  .field-grid {
    grid-template-columns: 1fr;
  }
}

.field {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.field label {
  font-size: var(--font-size-xs);
  font-weight: 600;
  color: var(--color-text-muted);
}

.field input,
.field select {
  padding: var(--input-padding-y) var(--input-padding-x);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  background: var(--input-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--font-size-sm);
}

.chain-footer {
  display: flex;
  justify-content: space-between;
  gap: var(--space-3);
}

.btn-sm {
  padding: var(--space-1) var(--space-2);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-size: var(--font-size-xs);
  cursor: pointer;
}

.btn-danger {
  border-color: var(--badge-alert-fg);
  color: var(--badge-alert-fg);
}

.btn-primary,
.btn-secondary {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-primary {
  border: var(--border-width-thin) solid var(--button-primary-bg);
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-secondary {
  border: var(--button-border-line);
  background: var(--button-bg);
  color: var(--button-fg);
}

.btn-sm:disabled,
.btn-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
