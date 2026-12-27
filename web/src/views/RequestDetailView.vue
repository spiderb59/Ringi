<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import StatusBadge from '../components/ui/StatusBadge.vue'
import DecisionModal, { type DecisionAction } from '../components/ui/DecisionModal.vue'
import { useAuthStore } from '../stores/auth'
import { useWorkflow } from '../composables/useWorkflow'
import { useFormatters } from '../composables/useFormatters'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const wf = useWorkflow()
const fmt = useFormatters()

const requestId = computed(() => String(route.params.id ?? ''))
const currentLocale = computed<'ja' | 'en'>(() => (locale.value === 'en' ? 'en' : 'ja'))
const commentBody = ref('')
const modalOpen = ref(false)
const modalAction = ref<DecisionAction>('approve')

const req = computed(() => wf.detail.value)
const isApplicant = computed(() => req.value?.applicant_id === auth.user?.id)
const activeStep = computed(() => req.value?.steps.find((s) => s.status === 'active') ?? null)
const canAct = computed(
  () =>
    req.value?.status === 'in_review' &&
    Boolean(activeStep.value) &&
    activeStep.value?.assignee_user_id === auth.user?.id,
)
const canWithdraw = computed(
  () =>
    isApplicant.value && (req.value?.status === 'in_review' || req.value?.status === 'returned'),
)
const isDecided = computed(
  () => req.value?.status === 'approved' || req.value?.status === 'rejected',
)

const cycles = computed(() => {
  const map = new Map<number, NonNullable<typeof req.value>['steps']>()
  for (const st of req.value?.steps ?? []) {
    const arr = map.get(st.cycle) ?? []
    arr.push(st)
    map.set(st.cycle, arr)
  }
  return Array.from(map.entries()).sort((a, b) => a[0] - b[0])
})

function openModal(action: DecisionAction): void {
  modalAction.value = action
  modalOpen.value = true
}

async function confirmModal(comment: string): Promise<void> {
  if (!req.value) return
  if (modalAction.value === 'withdraw') {
    const res = await wf.withdraw(req.value.id, comment)
    if (res) modalOpen.value = false
    return
  }
  if (!activeStep.value) return
  const res = await wf.actOnStep(req.value.id, activeStep.value.id, modalAction.value, comment)
  if (res) modalOpen.value = false
}

async function submitDraft(): Promise<void> {
  if (!req.value) return
  await wf.submitDraft(req.value.id)
}

async function submitComment(): Promise<void> {
  if (!req.value || !commentBody.value.trim()) return
  const ok = await wf.postComment(req.value.id, commentBody.value.trim())
  if (ok) commentBody.value = ''
}

function formatYen(amount: number | null | undefined): string {
  if (amount == null) return '—'
  return `¥${amount.toLocaleString(currentLocale.value === 'ja' ? 'ja-JP' : 'en-US')}`
}

onMounted(() => {
  void wf.fetchDetail(requestId.value)
})
</script>

<template>
  <section class="page" data-testid="request-detail-view">
    <nav class="breadcrumbs" :aria-label="t('common.breadcrumb')">
      <button type="button" class="crumb-link" @click="router.push('/requests')">
        {{ t('workflow.myTitle') }}
      </button>
      <span aria-hidden="true">/</span>
      <span>{{ req ? `#${req.request_number}` : '…' }}</span>
    </nav>

    <div v-if="wf.loading.value && !req" class="panel">{{ t('workflow.loading') }}</div>
    <div v-else-if="!req" class="panel error-panel" role="alert">{{ wf.error.value }}</div>

    <template v-else>
      <header class="page-header">
        <div>
          <div class="title-row">
            <h1 class="page-title">{{ req.title }}</h1>
            <StatusBadge :status="req.status" />
          </div>
          <p class="page-subtitle mono">
            #{{ req.request_number }} · {{ formatYen(req.amount_yen) }} ·
            {{ t('workflow.cycleLabel', { cycle: req.cycle }) }}
          </p>
        </div>

        <div class="header-actions">
          <button
            v-if="isDecided"
            type="button"
            class="btn"
            data-testid="detail-print-btn"
            @click="router.push(`/requests/${encodeURIComponent(req.id)}/print`)"
          >
            {{ t('workflow.printView') }}
          </button>
          <button
            v-if="isApplicant && (req.status === 'draft' || req.status === 'returned')"
            type="button"
            class="btn"
            data-testid="detail-edit-btn"
            @click="router.push(`/requests/${encodeURIComponent(req.id)}/edit`)"
          >
            {{ req.status === 'returned' ? t('workflow.resubmit') : t('workflow.editDraft') }}
          </button>
          <button
            v-if="isApplicant && req.status === 'draft'"
            type="button"
            class="btn btn-primary"
            :disabled="wf.saving.value"
            data-testid="detail-submit-btn"
            @click="submitDraft"
          >
            {{ t('workflow.submit') }}
          </button>
          <button
            v-if="canWithdraw"
            type="button"
            class="btn btn-danger-outline"
            data-testid="detail-withdraw-btn"
            @click="openModal('withdraw')"
          >
            {{ t('workflow.withdraw') }}
          </button>
        </div>
      </header>

      <div v-if="canAct" class="panel action-bar" data-testid="detail-step-actions">
        <span>{{ t('workflow.actionRequiredPrompt') }}</span>
        <div class="action-buttons">
          <button
            type="button"
            class="btn btn-primary"
            data-testid="detail-approve-btn"
            @click="openModal('approve')"
          >
            {{ t('workflow.approve') }}
          </button>
          <button
            type="button"
            class="btn"
            data-testid="detail-return-btn"
            @click="openModal('return')"
          >
            {{ t('workflow.return') }}
          </button>
          <button
            type="button"
            class="btn btn-danger-outline"
            data-testid="detail-reject-btn"
            @click="openModal('reject')"
          >
            {{ t('workflow.reject') }}
          </button>
        </div>
      </div>

      <div class="panel">
        <h2 class="section-title">{{ t('workflow.fieldDetails') }}</h2>
        <p class="details-body">{{ req.details || '—' }}</p>
        <p v-if="req.withdraw_reason" class="withdraw-note">
          <strong>{{ t('workflow.withdrawReasonLabel') }}:</strong> {{ req.withdraw_reason }}
        </p>
      </div>

      <div class="panel" data-testid="detail-timeline">
        <h2 class="section-title">{{ t('workflow.timelineTitle') }}</h2>
        <div v-for="[cycleNo, steps] in cycles" :key="cycleNo" class="cycle-block">
          <h3 class="cycle-heading">{{ t('workflow.cycleLabel', { cycle: cycleNo }) }}</h3>
          <ol class="step-list">
            <li v-for="st in steps" :key="st.id" class="step-item">
              <div class="step-header">
                <span class="step-title">
                  {{ st.position }}. {{ currentLocale === 'en' ? st.name_en : st.name_ja }}
                </span>
                <StatusBadge :status="st.status" />
              </div>
              <p v-if="st.comment" class="step-comment">{{ st.comment }}</p>
              <p v-if="st.decided_at" class="step-time mono">{{ fmt.dateTime(st.decided_at) }}</p>
            </li>
          </ol>
        </div>
      </div>

      <div class="panel" data-testid="detail-watchers">
        <h2 class="section-title">{{ t('workflow.watchersTitle') }}</h2>
        <ul v-if="wf.watchers.value.length > 0" class="watcher-list">
          <li v-for="w in wf.watchers.value" :key="w.user_id" class="watcher-item">
            <span>{{ currentLocale === 'en' ? w.display_name_en : w.display_name_ja }}</span>
            <button
              v-if="isApplicant"
              type="button"
              class="btn btn-sm"
              @click="wf.removeWatcher(req.id, w.user_id)"
            >
              {{ t('workflow.remove') }}
            </button>
          </li>
        </ul>
        <p v-else class="muted-text">{{ t('workflow.watchersEmpty') }}</p>
      </div>

      <div class="panel" data-testid="detail-comments">
        <h2 class="section-title">{{ t('workflow.commentsTitle') }}</h2>
        <ul v-if="wf.comments.value.length > 0" class="comment-list">
          <li v-for="cm in wf.comments.value" :key="cm.id" class="comment-item">
            <div class="comment-meta">
              <strong>{{ currentLocale === 'en' ? cm.author_name_en : cm.author_name_ja }}</strong>
              <span class="mono">{{ fmt.dateTime(cm.created_at) }}</span>
            </div>
            <p class="comment-body">{{ cm.body }}</p>
          </li>
        </ul>
        <p v-else class="muted-text">{{ t('workflow.commentsEmpty') }}</p>

        <form v-if="req.status !== 'draft'" class="comment-form" @submit.prevent="submitComment">
          <textarea
            v-model="commentBody"
            rows="2"
            class="input textarea"
            :placeholder="t('workflow.commentPlaceholder')"
            data-testid="comment-input"
          />
          <button
            type="submit"
            class="btn btn-primary"
            :disabled="wf.saving.value || !commentBody.trim()"
            data-testid="comment-submit-btn"
          >
            {{ t('workflow.postComment') }}
          </button>
        </form>
      </div>
    </template>

    <DecisionModal
      :open="modalOpen"
      :action="modalAction"
      :title="req?.title ?? ''"
      :busy="wf.saving.value"
      @confirm="confirmModal"
      @cancel="modalOpen = false"
    />
  </section>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.breadcrumbs {
  display: flex;
  gap: var(--space-2);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.crumb-link {
  border: none;
  background: transparent;
  padding: 0;
  color: var(--color-text-accent);
  cursor: pointer;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--space-4);
  flex-wrap: wrap;
}

.title-row {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  flex-wrap: wrap;
}

.page-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}

.page-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.header-actions,
.action-buttons {
  display: flex;
  gap: var(--space-2);
  flex-wrap: wrap;
}

.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.error-panel {
  color: var(--color-status-alert);
  border-color: var(--color-border-alert);
}

.action-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  flex-wrap: wrap;
  border-color: var(--color-text-accent);
}

.section-title {
  margin: 0 0 var(--space-3);
  font-size: var(--font-size-base);
  color: var(--color-text-accent);
}

.details-body {
  margin: 0;
  white-space: pre-wrap;
}

.withdraw-note {
  margin: var(--space-3) 0 0;
  color: var(--color-status-alert);
  font-size: var(--font-size-sm);
}

.cycle-heading {
  margin: var(--space-3) 0 var(--space-2);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.step-list,
.watcher-list,
.comment-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.step-item,
.comment-item {
  padding: var(--space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
}

.step-header,
.comment-meta,
.watcher-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-2);
}

.step-title {
  font-weight: 600;
  font-size: var(--font-size-sm);
}

.step-comment,
.comment-body {
  margin: var(--space-2) 0 0;
  font-size: var(--font-size-sm);
}

.step-time,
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

.input {
  width: 100%;
  padding: var(--input-padding-y) var(--input-padding-x);
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  font-size: var(--font-size-sm);
  font-family: var(--font-ui);
  color: var(--color-text-primary);
}

.mono {
  font-family: var(--font-mono);
}

.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: 1px solid var(--button-border);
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

.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-danger-outline {
  color: var(--color-status-alert);
  border-color: var(--color-border-alert);
}
</style>
