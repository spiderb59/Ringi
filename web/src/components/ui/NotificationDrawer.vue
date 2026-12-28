<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { NotificationItem } from '../../api/client'
import { useFormatters } from '../../composables/useFormatters'
import { useLocalized } from '../../composables/useLocalized'

const props = defineProps<{
  open: boolean
  items: readonly NotificationItem[]
  unreadCount: number
  loading?: boolean
}>()

const emit = defineEmits<{
  close: []
  markRead: [id: string]
  markAllRead: []
}>()

const { t } = useI18n()
const fmt = useFormatters()
const { pick } = useLocalized()
const closeBtnRef = ref<HTMLButtonElement | null>(null)
let previouslyFocused: HTMLElement | null = null

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && props.open) {
    event.preventDefault()
    emit('close')
  }
}

watch(
  () => props.open,
  async (isOpen) => {
    if (isOpen) {
      previouslyFocused =
        document.activeElement instanceof HTMLElement ? document.activeElement : null
      document.addEventListener('keydown', onKeydown)
      await nextTick()
      closeBtnRef.value?.focus()
    } else {
      document.removeEventListener('keydown', onKeydown)
      await nextTick()
      previouslyFocused?.focus()
      previouslyFocused = null
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <aside
    v-if="open"
    class="notif-drawer"
    role="region"
    :aria-label="t('notifications.title')"
    data-testid="notification-drawer"
  >
    <header class="drawer-header">
      <div class="drawer-title-row">
        <h2 class="drawer-title">{{ t('notifications.title') }}</h2>
        <span class="unread-badge mono" data-testid="notification-unread-badge">
          {{ unreadCount }}
        </span>
      </div>
      <div class="drawer-actions">
        <button
          v-if="unreadCount > 0"
          type="button"
          class="btn-link"
          data-testid="notification-mark-all-btn"
          @click="emit('markAllRead')"
        >
          {{ t('notifications.markAllRead') }}
        </button>
        <button
          ref="closeBtnRef"
          type="button"
          class="btn-link"
          data-testid="notification-close-btn"
          @click="emit('close')"
        >
          {{ t('common.dismiss') }}
        </button>
      </div>
    </header>

    <div v-if="loading" class="drawer-empty" aria-live="polite">{{ t('workflow.loading') }}</div>
    <div v-else-if="items.length === 0" class="drawer-empty" data-testid="notification-empty">
      {{ t('notifications.empty') }}
    </div>
    <ul v-else class="notif-list">
      <li
        v-for="item in items"
        :key="item.id"
        class="notif-item"
        :class="{ 'notif-unread': !item.read_at }"
        :data-testid="`notification-item-${item.id}`"
      >
        <div class="notif-head">
          <strong>{{ pick(item, 'title') }}</strong>
          <button
            v-if="!item.read_at"
            type="button"
            class="btn-link"
            :data-testid="`notification-read-${item.id}`"
            @click="emit('markRead', item.id)"
          >
            {{ t('notifications.markRead') }}
          </button>
        </div>
        <p class="notif-body">{{ pick(item, 'body') }}</p>
        <span class="notif-time">{{ fmt.dateTime(item.created_at) }}</span>
      </li>
    </ul>
  </aside>
</template>

<style scoped>
.notif-drawer {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  width: 100%;
  max-width: var(--size-auth-card);
  z-index: var(--z-modal);
  background: var(--card-bg);
  border-left: var(--card-border-line);
  box-shadow: var(--shadow-elevated);
  display: flex;
  flex-direction: column;
  padding: var(--space-4);
  overflow-y: auto;
}

.drawer-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-2);
  padding-bottom: var(--space-3);
  border-bottom: var(--table-border-line);
}

.drawer-title-row {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.drawer-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-lg);
  color: var(--color-text-accent);
}

.unread-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: var(--space-6);
  padding: 0 var(--space-2);
  border-radius: var(--badge-radius);
  background: var(--color-status-alert);
  color: var(--color-text-on-accent);
  font-size: var(--font-size-xs);
  font-weight: 700;
}

.mono {
  font-family: var(--font-mono);
}

.drawer-actions {
  display: flex;
  gap: var(--space-3);
}

.btn-link {
  border: none;
  background: transparent;
  padding: 0;
  color: var(--color-text-accent);
  font-size: var(--font-size-xs);
  font-weight: 600;
  cursor: pointer;
}

.btn-link:hover {
  text-decoration: underline;
}

.drawer-empty {
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}

.notif-list {
  list-style: none;
  margin: var(--space-3) 0 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.notif-item {
  padding: var(--space-3);
  border: var(--table-border-line);
  border-radius: var(--radius-sm);
  background: var(--color-bg-surface);
}

.notif-unread {
  border-left: var(--border-width-accent) solid var(--color-status-alert);
  background: var(--color-bg-canvas);
}

.notif-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--font-size-sm);
}

.notif-body {
  margin: var(--space-1) 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-primary);
}

.notif-time {
  font-size: var(--font-size-xs);
  font-family: var(--font-mono);
  color: var(--color-text-muted);
}

@media print {
  .notif-drawer {
    display: none;
  }
}
</style>
