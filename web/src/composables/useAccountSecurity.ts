import { ref } from 'vue'
import {
  ApiClientError,
  getActiveApiClient,
  type ApiClient,
  type PasskeyItem,
} from '../api/client'
import {
  WebAuthnCeremonyError,
  isWebAuthnSupported,
  runBrowserPasskeyRegistration,
} from './useWebAuthn'
import { useAuthStore } from '../stores/auth'
import { useRetryCooldown } from './useRetryCooldown'

export type PasskeyRegistrationRunner = (
  optionsWrapper: Record<string, unknown>,
) => Promise<Record<string, unknown>>

export interface UseAccountSecurityOptions {
  api?: ApiClient
  registrationRunner?: PasskeyRegistrationRunner
  checkWebAuthnSupport?: () => boolean
}

export function useAccountSecurity(options: UseAccountSecurityOptions = {}) {
  const getApi = (): ApiClient => options.api ?? getActiveApiClient()
  const registrationRunner = options.registrationRunner ?? runBrowserPasskeyRegistration
  const checkSupport = options.checkWebAuthnSupport ?? isWebAuthnSupported
  const auth = useAuthStore()
  const passwordCooldown = useRetryCooldown()

  const passkeys = ref<PasskeyItem[]>([])
  const listStatus = ref<'idle' | 'loading' | 'ready' | 'error'>('idle')
  const passkeySupported = ref<boolean>(checkSupport())

  const newLabel = ref('')
  const registering = ref(false)
  const editingId = ref<string | null>(null)
  const editingLabel = ref('')
  const savingRenameId = ref<string | null>(null)
  const confirmingDeleteId = ref<string | null>(null)
  const deletingId = ref<string | null>(null)

  const passkeyNoticeKey = ref<string | null>(null)
  const passkeyErrorKey = ref<string | null>(null)

  const currentPassword = ref('')
  const newPassword = ref('')
  const confirmPassword = ref('')
  const updatingPassword = ref(false)
  const passwordNoticeKey = ref<string | null>(null)
  const passwordErrorKey = ref<string | null>(null)

  async function loadPasskeys(): Promise<void> {
    listStatus.value = 'loading'
    passkeyErrorKey.value = null
    try {
      const res = await getApi().listMyPasskeys()
      passkeys.value = res.passkeys
      listStatus.value = 'ready'
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 401) {
        await auth.refreshProfile()
        return
      }
      listStatus.value = 'error'
    }
  }

  async function registerPasskey(): Promise<boolean> {
    passkeyNoticeKey.value = null
    passkeyErrorKey.value = null
    const trimmed = newLabel.value.trim()
    if (trimmed.length === 0 || trimmed.length > 100) {
      passkeyErrorKey.value = 'security.labelRequired'
      return false
    }
    if (!passkeySupported.value) {
      passkeyErrorKey.value = 'security.passkeyUnsupported'
      return false
    }

    registering.value = true
    try {
      const beginRes = await getApi().beginPasskeyRegistration()
      const credential = await registrationRunner(beginRes.options)
      const created = await getApi().finishPasskeyRegistration({
        label: trimmed,
        credential,
      })
      passkeys.value = [created, ...passkeys.value]
      newLabel.value = ''
      passkeyNoticeKey.value = 'security.passkeyRegisteredNotice'
      await auth.refreshProfile()
      return true
    } catch (err) {
      if (err instanceof WebAuthnCeremonyError) {
        if (err.kind === 'cancelled') {
          passkeyErrorKey.value = 'security.passkeyCancelledError'
        } else if (err.kind === 'already_registered') {
          passkeyErrorKey.value = 'security.passkeyDuplicateError'
        } else if (err.kind === 'unsupported') {
          passkeyErrorKey.value = 'security.passkeyUnsupported'
        } else {
          passkeyErrorKey.value = 'security.passkeyActionError'
        }
      } else if (err instanceof ApiClientError && err.status === 409) {
        passkeyErrorKey.value = 'security.passkeyDuplicateError'
      } else if (err instanceof ApiClientError && err.status === 401) {
        await auth.refreshProfile()
      } else {
        passkeyErrorKey.value = 'security.passkeyActionError'
      }
      return false
    } finally {
      registering.value = false
    }
  }

  function beginRename(item: PasskeyItem): void {
    editingId.value = item.id
    editingLabel.value = item.label
    confirmingDeleteId.value = null
    passkeyErrorKey.value = null
    passkeyNoticeKey.value = null
  }

  function cancelRename(): void {
    editingId.value = null
    editingLabel.value = ''
  }

  async function saveRename(passkeyId: string): Promise<boolean> {
    passkeyNoticeKey.value = null
    passkeyErrorKey.value = null
    const trimmed = editingLabel.value.trim()
    if (trimmed.length === 0 || trimmed.length > 100) {
      passkeyErrorKey.value = 'security.labelRequired'
      return false
    }

    savingRenameId.value = passkeyId
    try {
      const updated = await getApi().updateMyPasskeyLabel(passkeyId, { label: trimmed })
      passkeys.value = passkeys.value.map((pk) => (pk.id === passkeyId ? updated : pk))
      editingId.value = null
      editingLabel.value = ''
      passkeyNoticeKey.value = 'security.passkeyRenamedNotice'
      return true
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 401) {
        await auth.refreshProfile()
      } else {
        passkeyErrorKey.value = 'security.passkeyActionError'
      }
      return false
    } finally {
      savingRenameId.value = null
    }
  }

  function requestDelete(passkeyId: string): void {
    confirmingDeleteId.value = passkeyId
    editingId.value = null
    passkeyErrorKey.value = null
    passkeyNoticeKey.value = null
  }

  function cancelDelete(): void {
    confirmingDeleteId.value = null
  }

  async function confirmDelete(passkeyId: string): Promise<boolean> {
    passkeyNoticeKey.value = null
    passkeyErrorKey.value = null
    deletingId.value = passkeyId
    try {
      await getApi().deleteMyPasskey(passkeyId)
      passkeys.value = passkeys.value.filter((pk) => pk.id !== passkeyId)
      confirmingDeleteId.value = null
      passkeyNoticeKey.value = 'security.passkeyDeletedNotice'
      await auth.refreshProfile()
      return true
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 401) {
        await auth.refreshProfile()
      } else {
        passkeyErrorKey.value = 'security.passkeyActionError'
      }
      return false
    } finally {
      deletingId.value = null
    }
  }

  async function submitPasswordChange(): Promise<boolean> {
    passwordNoticeKey.value = null
    passwordErrorKey.value = null

    if (currentPassword.value.length === 0) {
      passwordErrorKey.value = 'security.passwordCurrentRequired'
      return false
    }
    if (Array.from(newPassword.value).length < 12) {
      passwordErrorKey.value = 'security.passwordTooShort'
      return false
    }
    if (newPassword.value !== confirmPassword.value) {
      passwordErrorKey.value = 'security.passwordMismatch'
      return false
    }

    updatingPassword.value = true
    try {
      await getApi().updatePassword({
        current_password: currentPassword.value,
        new_password: newPassword.value,
      })
      currentPassword.value = ''
      newPassword.value = ''
      confirmPassword.value = ''
      passwordNoticeKey.value = 'security.passwordUpdatedNotice'
      return true
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 429) {
        if (err.retryAfterSeconds !== null) {
          passwordCooldown.start(err.retryAfterSeconds)
          passwordErrorKey.value = 'security.passwordRateLimitedSeconds'
        } else {
          passwordErrorKey.value = 'security.passwordRateLimited'
        }
      } else {
        passwordErrorKey.value = 'security.passwordUpdateError'
      }
      return false
    } finally {
      updatingPassword.value = false
    }
  }

  return {
    passkeys,
    listStatus,
    passkeySupported,
    newLabel,
    registering,
    editingId,
    editingLabel,
    savingRenameId,
    confirmingDeleteId,
    deletingId,
    passkeyNoticeKey,
    passkeyErrorKey,
    currentPassword,
    newPassword,
    confirmPassword,
    updatingPassword,
    passwordNoticeKey,
    passwordErrorKey,
    passwordCooldown,
    loadPasskeys,
    registerPasskey,
    beginRename,
    cancelRename,
    saveRename,
    requestDelete,
    cancelDelete,
    confirmDelete,
    submitPasswordChange,
  }
}
