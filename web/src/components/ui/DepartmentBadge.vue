<script setup lang="ts">
defineProps<{
  label: string
}>()
</script>

<template>
  <span class="dept-badge" data-testid="department-badge">{{ label }}</span>
</template>

<style scoped>
.dept-badge {
  display: inline-flex;
  align-items: center;
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  border: 1px solid var(--color-border-default);
  background: var(--color-bg-canvas);
  color: var(--color-text-primary);
  font-size: var(--font-size-xs);
  font-weight: 500;
  white-space: nowrap;
}
</style>
