<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PasskeyManagerCard from '../components/security/PasskeyManagerCard.vue'
import PasswordChangeCard from '../components/security/PasswordChangeCard.vue'
import SecurityProfileCard from '../components/security/SecurityProfileCard.vue'
import { useAccountSecurity } from '../composables/useAccountSecurity'
import { useInitialFocus } from '../composables/useFocusManagement'
import { useAuthStore } from '../stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const sec = useAccountSecurity()

const headingRef = ref<HTMLHeadingElement | null>(null)
const passkeyCardRef = ref<InstanceType<typeof PasskeyManagerCard> | null>(null)
const passwordCardRef = ref<InstanceType<typeof PasswordChangeCard> | null>(null)

useInitialFocus(headingRef)

onMounted(() => {
  void sec.loadPasskeys()
})

async function onRegisterPasskey(): Promise<void> {
  const ok = await sec.registerPasskey()
  if (!ok) {
    passkeyCardRef.value?.focusError()
  }
}

async function onSaveRename(passkeyId: string): Promise<void> {
  const ok = await sec.saveRename(passkeyId)
  if (!ok) {
    passkeyCardRef.value?.focusError()
  }
}

async function onConfirmDelete(passkeyId: string): Promise<void> {
  const ok = await sec.confirmDelete(passkeyId)
  if (!ok) {
    passkeyCardRef.value?.focusError()
  }
}

async function onUpdatePassword(): Promise<void> {
  const ok = await sec.submitPasswordChange()
  if (!ok) {
    passwordCardRef.value?.focusError()
  }
}
</script>

<template>
  <div class="security-page" data-testid="account-security-view">
    <h2 ref="headingRef" tabindex="-1" class="page-heading">{{ t('security.heading') }}</h2>

    <SecurityProfileCard v-if="auth.user" :user="auth.user" />

    <PasskeyManagerCard
      ref="passkeyCardRef"
      v-model:new-label="sec.newLabel.value"
      v-model:editing-label="sec.editingLabel.value"
      :passkeys="sec.passkeys.value"
      :list-status="sec.listStatus.value"
      :passkey-supported="sec.passkeySupported.value"
      :registering="sec.registering.value"
      :saving-rename-id="sec.savingRenameId.value"
      :confirming-delete-id="sec.confirmingDeleteId.value"
      :deleting-id="sec.deletingId.value"
      :editing-id="sec.editingId.value"
      :error-key="sec.passkeyErrorKey.value"
      :notice-key="sec.passkeyNoticeKey.value"
      @reload="sec.loadPasskeys()"
      @register="onRegisterPasskey"
      @begin-rename="sec.beginRename"
      @save-rename="onSaveRename"
      @cancel-rename="sec.cancelRename()"
      @request-delete="sec.requestDelete"
      @confirm-delete="onConfirmDelete"
      @cancel-delete="sec.cancelDelete()"
    />

    <PasswordChangeCard
      ref="passwordCardRef"
      v-model:current-password="sec.currentPassword.value"
      v-model:new-password="sec.newPassword.value"
      v-model:confirm-password="sec.confirmPassword.value"
      :updating="sec.updatingPassword.value"
      :is-cooling-down="sec.passwordCooldown.isCoolingDown.value"
      :remaining-seconds="sec.passwordCooldown.remainingSeconds.value"
      :error-key="sec.passwordErrorKey.value"
      :notice-key="sec.passwordNoticeKey.value"
      @submit="onUpdatePassword"
    />
  </div>
</template>

<style scoped>
.security-page {
  display: grid;
  gap: var(--space-6);
  margin-bottom: var(--space-6);
}

.page-heading {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}

.page-heading:focus {
  outline: none;
}
</style>
