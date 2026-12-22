<script setup lang="ts">
import { reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminDepartmentDetail, DepartmentTier } from '../../../api/client'
import type { UserFilterState } from '../../../composables/useAdminUsers'

defineProps<{
  departments: AdminDepartmentDetail[]
}>()

const emit = defineEmits<{
  apply: [filters: UserFilterState]
}>()

const { t, locale } = useI18n()

const filters = reactive<UserFilterState>({
  search: '',
  department_id: '',
  department_tier: '' as '' | DepartmentTier,
  status: '' as '' | 'active' | 'inactive',
})

function handleSubmit(): void {
  emit('apply', { ...filters })
}
</script>

<template>
  <form class="panel filter-bar" data-testid="users-filter-form" @submit.prevent="handleSubmit">
    <label class="field">
      <span>{{ t('admin.users.filterSearchLabel') }}</span>
      <input
        v-model="filters.search"
        type="search"
        autocomplete="off"
        data-testid="users-filter-search"
      />
    </label>
    <label class="field">
      <span>{{ t('admin.users.filterDepartmentLabel') }}</span>
      <select v-model="filters.department_id" data-testid="users-filter-department">
        <option value="">{{ t('admin.users.filterAll') }}</option>
        <option v-for="d in departments" :key="d.id" :value="d.id">
          {{ locale === 'ja' ? d.name_ja : d.name_en }}
        </option>
      </select>
    </label>
    <label class="field">
      <span>{{ t('admin.users.filterTierLabel') }}</span>
      <select v-model="filters.department_tier" data-testid="users-filter-tier">
        <option value="">{{ t('admin.users.filterAll') }}</option>
        <option value="employee">{{ t('security.tierEmployee') }}</option>
        <option value="manager">{{ t('security.tierManager') }}</option>
        <option value="department_head">{{ t('security.tierDepartmentHead') }}</option>
      </select>
    </label>
    <label class="field">
      <span>{{ t('admin.users.filterStatusLabel') }}</span>
      <select v-model="filters.status" data-testid="users-filter-status">
        <option value="">{{ t('admin.users.filterAll') }}</option>
        <option value="active">{{ t('admin.active') }}</option>
        <option value="inactive">{{ t('admin.inactive') }}</option>
      </select>
    </label>
    <button type="submit" class="btn">{{ t('admin.users.applyFiltersButton') }}</button>
  </form>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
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
}
.field input,
.field select {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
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
</style>
