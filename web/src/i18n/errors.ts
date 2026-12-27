import { ApiClientError, type ErrorReason } from '../api/client'

export type TranslateFn = (key: string, params?: Record<string, string | number>) => string

export interface LocalizedApiError {
  banner: string
  fields: Record<string, string>
}

// Exhaustive map from the generated OpenAPI ErrorReason union to i18n keys.
// Adding a new backend reason without updating this map is a TypeScript compile error.
export const ERROR_REASON_KEYS: Record<ErrorReason, string> = {
  required: 'errors.reason.required',
  too_long: 'errors.reason.too_long',
  too_short: 'errors.reason.too_short',
  out_of_range: 'errors.reason.out_of_range',
  invalid_format: 'errors.reason.invalid_format',
  invalid_choice: 'errors.reason.invalid_choice',
  invalid_value: 'errors.reason.invalid_value',
  invalid_tier: 'errors.reason.invalid_tier',
  self_report: 'errors.reason.self_report',
  manager_not_found: 'errors.reason.manager_not_found',
  manager_inactive: 'errors.reason.manager_inactive',
  manager_other_department: 'errors.reason.manager_other_department',
  manager_tier_too_low: 'errors.reason.manager_tier_too_low',
  reports_to_cycle: 'errors.reason.reports_to_cycle',
  invalid_primary_leader: 'errors.reason.invalid_primary_leader',
  invalid_reference: 'errors.reason.invalid_reference',
  email_taken: 'errors.reason.email_taken',
  department_code_taken: 'errors.reason.department_code_taken',
  role_code_taken: 'errors.reason.role_code_taken',
  passkey_already_registered: 'errors.reason.passkey_already_registered',
  department_in_use: 'errors.reason.department_in_use',
  role_in_use: 'errors.reason.role_in_use',
  system_role_protected: 'errors.reason.system_role_protected',
  last_active_admin: 'errors.reason.last_active_admin',
  no_passkeys_enrolled: 'errors.reason.no_passkeys_enrolled',
  conflict: 'errors.reason.conflict',
  invalid_credentials: 'errors.reason.invalid_credentials',
  invalid_code: 'errors.reason.invalid_code',
  challenge_expired: 'errors.reason.challenge_expired',
  too_many_attempts: 'errors.reason.too_many_attempts',
  resend_cooldown: 'errors.reason.resend_cooldown',
  resend_limit_reached: 'errors.reason.resend_limit_reached',
  not_found: 'errors.reason.not_found',
  forbidden: 'errors.reason.forbidden',
  unauthenticated: 'errors.reason.unauthenticated',
  rate_limited: 'errors.reason.rate_limited',
  payload_too_large: 'errors.reason.payload_too_large',
  internal_error: 'errors.reason.internal_error',
}

function isKnownReason(value: unknown): value is ErrorReason {
  return typeof value === 'string' && Object.prototype.hasOwnProperty.call(ERROR_REASON_KEYS, value)
}

function statusFallbackKey(status: number): string {
  switch (status) {
    case 400:
    case 401:
    case 403:
    case 404:
    case 409:
    case 422:
    case 429:
      return `errors.status.${status}`
    default:
      return status >= 500 ? 'errors.status.5xx' : 'errors.unknown'
  }
}

function fieldLabel(field: string, t: TranslateFn): string {
  const key = `fields.${field}`
  const translated = t(key)
  return translated === key ? field : translated
}

function isTimeoutError(error: unknown): boolean {
  if (typeof error !== 'object' || error === null) return false
  const name = (error as { name?: unknown }).name
  return name === 'AbortError' || name === 'TimeoutError'
}

function isNetworkError(error: unknown): boolean {
  return error instanceof TypeError
}

/**
 * Translates an API or transport error into localized user-facing copy.
 * Raw server `error.message` strings are intentionally never returned.
 */
export function localizeApiError(error: unknown, t: TranslateFn): LocalizedApiError {
  if (error instanceof ApiClientError) {
    const fields: Record<string, string> = {}
    for (const detail of error.details) {
      if (!isKnownReason(detail.reason)) {
        fields[detail.field] = t(statusFallbackKey(error.status))
        continue
      }
      const params: Record<string, string | number> = {
        field: fieldLabel(detail.field, t),
      }
      if (detail.params) {
        for (const [k, v] of Object.entries(detail.params)) {
          if (typeof v === 'string' || typeof v === 'number') {
            params[k] = v
          }
        }
      }
      fields[detail.field] = t(ERROR_REASON_KEYS[detail.reason], params)
    }

    const firstFieldMsg = Object.values(fields)[0]
    if (error.details.length > 0 && firstFieldMsg) {
      return { banner: firstFieldMsg, fields }
    }
    if (isKnownReason(error.reason)) {
      return { banner: t(ERROR_REASON_KEYS[error.reason]), fields }
    }
    return { banner: t(statusFallbackKey(error.status)), fields }
  }

  if (isTimeoutError(error)) {
    return { banner: t('errors.timeout'), fields: {} }
  }
  if (isNetworkError(error)) {
    return { banner: t('errors.network'), fields: {} }
  }
  return { banner: t('errors.unknown'), fields: {} }
}
