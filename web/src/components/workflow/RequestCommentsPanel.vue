<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CommentItem } from '../../api/client'
import { useFormatters } from '../../composables/useFormatters'
import { useLocalized } from '../../composables/useLocalized'

defineProps<{
  comments: readonly CommentItem[]
  canComment: boolean
  busy: boolean
}>()

const emit = defineEmits<{
  post: [body: string]
}>()

const { t } = useI18n()
const fmt = useFormatters()
const { pick } = useLocalized()
const draft = ref('')

function handleSubmit(): void {
  const trimmed = draft.value.trim()
  if (!trimmed) return
  emit('post', trimmed)
  draft.value = ''
}
</script>

<template>
  <div class="panel" data-testid="detail-comments">
    <h2 class="section-title">{{ t('workflow.commentsTitle') }}</h2>
    <ul v-if="comments.length > 0" class="comment-list">
      <li v-for="cm in comments" :key="cm.id" class="comment-item">
        <div class="comment-meta">
          <strong>{{ pick(cm, 'author_name') }}</strong>
          <span class="mono">{{ fmt.dateTime(cm.created_at) }}</span>
        </div>
        <p class="comment-body">{{ cm.body }}</p>
      </li>
    </ul>
    <p v-else class="muted-text">{{ t('workflow.commentsEmpty') }}</p>

    <form v-if="canComment" class="comment-form" @submit.prevent="handleSubmit">
      <label for="detail-comment-input" class="sr-only">{{ t('workflow.commentsTitle') }}</label>
      <textarea
        id="detail-comment-input"
        v-model="draft"
        rows="2"
        class="input textarea"
        :placeholder="t('workflow.commentPlaceholder')"
        data-testid="comment-input"
      />
      <button
        type="submit"
        class="btn btn-primary"
        :disabled="busy || !draft.trim()"
        data-testid="comment-submit-btn"
      >
        {{ t('workflow.postComment') }}
      </button>
    </form>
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

.comment-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.comment-item {
  padding: var(--space-3);
  border: var(--table-border-line);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
}

.comment-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-2);
  flex-wrap: wrap;
}

.comment-body {
  margin: var(--space-2) 0 0;
  font-size: var(--font-size-sm);
  white-space: pre-wrap;
}

.muted-text {
  margin: var(--space-1) 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.comment-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  margin-top: var(--space-3);
  align-items: flex-end;
}

.sr-only {
  position: absolute;
  width: var(--size-sr-clip);
  height: var(--size-sr-clip);
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
}

.input {
  width: 100%;
  padding: var(--input-padding-y) var(--input-padding-x);
  background: var(--input-bg);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  font-size: var(--font-size-sm);
  font-family: var(--font-ui);
  color: var(--color-text-primary);
}

.textarea {
  resize: vertical;
}

.mono {
  font-family: var(--font-mono);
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

.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
