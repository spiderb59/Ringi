<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { WatcherItem } from '../../api/client'
import { useLocalized } from '../../composables/useLocalized'

defineProps<{
  watchers: readonly WatcherItem[]
  canManage: boolean
  busy: boolean
}>()

const emit = defineEmits<{
  remove: [userId: string]
}>()

const { t } = useI18n()
const { pick } = useLocalized()
</script>

<template>
  <div class="panel" data-testid="detail-watchers">
    <h2 class="section-title">{{ t('workflow.watchersTitle') }}</h2>
    <ul v-if="watchers.length > 0" class="watcher-list">
      <li v-for="w in watchers" :key="w.user_id" class="watcher-item">
        <span>{{ pick(w, 'display_name') }}</span>
        <button
          v-if="canManage"
          type="button"
          class="btn btn-sm"
          :disabled="busy"
          @click="emit('remove', w.user_id)"
        >
          {{ t('workflow.remove') }}
        </button>
      </li>
    </ul>
    <p v-else class="muted-text">{{ t('workflow.watchersEmpty') }}</p>
  </div>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.section-title {
  margin: 0 0 var(--space-3);
  font-size: var(--font-size-base);
  color: var(--color-text-accent);
}

.watcher-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.watcher-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-2);
}

.muted-text {
  margin: var(--space-1) 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-sm {
  min-height: auto;
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-xs);
}
</style>
