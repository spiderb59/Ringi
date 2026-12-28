<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import DecisionModal, { type DecisionAction } from '../components/ui/DecisionModal.vue'
import StatusBadge from '../components/ui/StatusBadge.vue'
import RequestCommentsPanel from '../components/workflow/RequestCommentsPanel.vue'
import RequestTimelinePanel from '../components/workflow/RequestTimelinePanel.vue'
import RequestWatchersPanel from '../components/workflow/RequestWatchersPanel.vue'
import { useFormatters } from '../composables/useFormatters'
import { useWorkflow } from '../composables/useWorkflow'
import { useAuthStore } from '../stores/auth'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const wf = useWorkflow()
const fmt = useFormatters()

const requestId = computed(() => String(route.params.id ?? ''))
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

async function handlePostComment(body: string): Promise<void> {
  if (!req.value) return
  await wf.postComment(req.value.id, body)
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

    <div v-if="wf.loading.value && !req" class="panel" aria-busy="true" aria-live="polite">
      {{ t('workflow.loading') }}
    </div>
    <div v-else-if="!req" class="panel error-panel" role="alert">
      <p>{{ wf.error.value }}</p>
      <button type="button" class="btn" @click="wf.fetchDetail(requestId)">
        {{ t('workflow.retry') }}
      </button>
    </div>

    <template v-else>
      <header class="page-header">
        <div>
          <div class="title-row">
            <h1 class="page-title">{{ req.title }}</h1>
            <StatusBadge :status="req.status" />
          </div>
          <p class="page-subtitle mono">
            #{{ req.request_number }} · {{ fmt.currencyYen(req.amount_yen) }} ·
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

      <RequestTimelinePanel :steps="req.steps" />

      <RequestWatchersPanel
        :watchers="wf.watchers.value"
        :can-manage="isApplicant"
        :busy="wf.saving.value"
        @remove="wf.removeWatcher(req.id, $event)"
      />

      <RequestCommentsPanel
        :comments="wf.comments.value"
        :can-comment="req.status !== 'draft'"
        :busy="wf.saving.value"
        @post="handlePostComment"
      />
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
  font-weight: 600;
  cursor: pointer;
}

.crumb-link:hover {
  text-decoration: underline;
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
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.error-panel {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  color: var(--color-status-alert);
  border-color: var(--color-border-alert);
}

.error-panel p {
  margin: 0;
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
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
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

.btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
