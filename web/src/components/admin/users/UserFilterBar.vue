<script setup lang="ts">
import { onBeforeUnmount, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminDepartmentDetail, DepartmentTier } from '../../../api/client'
import type { UserFilterState } from '../../../composables/useAdminUsers'

const props = defineProps<{
  departments: AdminDepartmentDetail[]
  modelValue: UserFilterState
}>()

const emit = defineEmits<{
  apply: [filters: UserFilterState]
}>()

const { t, locale } = useI18n()

const filters = reactive<UserFilterState>({
  search: props.modelValue.search,
  department_id: props.modelValue.department_id,
  department_tier: props.modelValue.department_tier,
  status: props.modelValue.status,
})

let debounceTimer: ReturnType<typeof setTimeout> | undefined

watch(
  () => props.modelValue,
  (next) => {
    filters.search = next.search
    filters.department_id = next.department_id
    filters.department_tier = next.department_tier
    filters.status = next.status
  },
  { deep: true },
)

function emitNow(): void {
  if (debounceTimer !== undefined) {
    clearTimeout(debounceTimer)
    debounceTimer = undefined
  }
  emit('apply', { ...filters })
}

function scheduleSearchEmit(): void {
  if (debounceTimer !== undefined) {
    clearTimeout(debounceTimer)
  }
  debounceTimer = setTimeout(() => {
    debounceTimer = undefined
    emit('apply', { ...filters })
  }, 300)
}

function clearAll(): void {
  filters.search = ''
  filters.department_id = ''
  filters.department_tier = '' as '' | DepartmentTier
  filters.status = '' as '' | 'active' | 'inactive'
  emitNow()
}

onBeforeUnmount(() => {
  if (debounceTimer !== undefined) {
    clearTimeout(debounceTimer)
  }
})
</script>

<template>
  <form class="panel filter-bar" data-testid="users-filter-form" @submit.prevent="emitNow">
    <label class="field field-search">
      <span>{{ t('admin.users.filterSearchLabel') }}</span>
      <input
        v-model="filters.search"
        type="search"
        autocomplete="off"
        data-testid="users-filter-search"
        @input="scheduleSearchEmit"
      />
    </label>
    <label class="field">
      <span>{{ t('admin.users.filterDepartmentLabel') }}</span>
      <select
        v-model="filters.department_id"
        data-testid="users-filter-department"
        @change="emitNow"
      >
        <option value="">{{ t('admin.users.filterAll') }}</option>
        <option v-for="d in departments" :key="d.id" :value="d.id">
          {{ locale === 'ja' ? d.name_ja : d.name_en }}
        </option>
      </select>
    </label>
    <label class="field">
      <span>{{ t('admin.users.filterTierLabel') }}</span>
      <select
        v-model="filters.department_tier"
        data-testid="users-filter-tier"
        @change="emitNow"
      >
        <option value="">{{ t('admin.users.filterAll') }}</option>
        <option value="employee">{{ t('security.tierEmployee') }}</option>
        <option value="manager">{{ t('security.tierManager') }}</option>
        <option value="department_head">{{ t('security.tierDepartmentHead') }}</option>
      </select>
    </label>
    <label class="field">
      <span>{{ t('admin.users.filterStatusLabel') }}</span>
      <select v-model="filters.status" data-testid="users-filter-status" @change="emitNow">
        <option value="">{{ t('admin.users.filterAll') }}</option>
        <option value="active">{{ t('admin.active') }}</option>
        <option value="inactive">{{ t('admin.inactive') }}</option>
      </select>
    </label>
    <div class="filter-actions">
      <button type="submit" class="btn">{{ t('admin.users.applyFiltersButton') }}</button>
      <button
        type="button"
        class="btn btn-ghost"
        data-testid="users-filter-clear"
        @click="clearAll"
      >
        {{ t('common.clearFilters') }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--space-4);
}
.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  align-items: end;
}
.field {
  display: grid;
  gap: var(--space-1);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.field-search {
  flex: 1 1 14rem;
}
.field input,
.field select {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
}
.filter-actions {
  display: flex;
  gap: var(--space-2);
}
.btn {
  min-height: var(--size-control-min-h);
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  font-size: var(--font-size-sm);
  cursor: pointer;
}
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}
.btn-ghost {
  color: var(--color-text-muted);
}
</style>
