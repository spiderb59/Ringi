import type { components, paths } from './schema'

export type MetaResponse =
  paths['/api/v1/meta']['get']['responses']['200']['content']['application/json']

export type AuthMethod = components['schemas']['AuthMethod']
export type Locale = components['schemas']['Locale']
export type DepartmentTier = components['schemas']['DepartmentTier']
export type ErrorDetail = components['schemas']['ErrorDetail']
export type ErrorReason = components['schemas']['ErrorReason']
export type ErrorResponse = components['schemas']['ErrorResponse']

export type LoginRequest = components['schemas']['LoginRequest']
export type LoginChallengeResponse = components['schemas']['LoginChallengeResponse']
export type VerifyEmailOTPRequest = components['schemas']['VerifyEmailOTPRequest']
export type ResendEmailOTPResponse = components['schemas']['ResendEmailOTPResponse']
export type WebAuthnOptionsResponse = components['schemas']['WebAuthnOptionsResponse']
export type WebAuthnAssertionRequest = components['schemas']['WebAuthnAssertionRequest']
export type AuthCompleteResponse = components['schemas']['AuthCompleteResponse']
export type AuthMeResponse = components['schemas']['AuthMeResponse']
export type UpdatePreferencesRequest = components['schemas']['UpdatePreferencesRequest']
export type UserPreferencesResponse = components['schemas']['UserPreferencesResponse']
export type UpdatePasswordRequest = components['schemas']['UpdatePasswordRequest']
export type PasskeyItem = components['schemas']['PasskeyItem']
export type PasskeyListResponse = components['schemas']['PasskeyListResponse']
export type PasskeyRegistrationFinishRequest =
  components['schemas']['PasskeyRegistrationFinishRequest']
export type UpdatePasskeyLabelRequest = components['schemas']['UpdatePasskeyLabelRequest']

export type TierLabelEntry = components['schemas']['TierLabelEntry']
export type TierLabelState = components['schemas']['TierLabelState']
export type TierLabelsResponse = components['schemas']['TierLabelsResponse']
export type UpdateTierLabelsRequest = components['schemas']['UpdateTierLabelsRequest']
export type AdminDepartmentDetail = components['schemas']['AdminDepartmentDetail']
export type AdminDepartmentListResponse = components['schemas']['AdminDepartmentListResponse']
export type CreateDepartmentRequest = components['schemas']['CreateDepartmentRequest']
export type UpdateDepartmentRequest = components['schemas']['UpdateDepartmentRequest']
export type UserDirectoryItem = components['schemas']['UserDirectoryItem']
export type UserDirectoryListResponse = components['schemas']['UserDirectoryListResponse']
export type AdminUserDetail = components['schemas']['AdminUserDetail']
export type AdminUserListResponse = components['schemas']['AdminUserListResponse']
export type CreateUserRequest = components['schemas']['CreateUserRequest']
export type UpdateUserRequest = components['schemas']['UpdateUserRequest']
export type ReplaceUserRolesRequest = components['schemas']['ReplaceUserRolesRequest']
export type RevokeCountResponse = components['schemas']['RevokeCountResponse']
export type PermissionItem = components['schemas']['PermissionItem']
export type PermissionListResponse = components['schemas']['PermissionListResponse']
export type RoleDetail = components['schemas']['RoleDetail']
export type RoleListResponse = components['schemas']['RoleListResponse']
export type CreateRoleRequest = components['schemas']['CreateRoleRequest']
export type UpdateRoleRequest = components['schemas']['UpdateRoleRequest']
export type AmountPolicy = components['schemas']['AmountPolicy']
export type WorkflowTargetKind = components['schemas']['WorkflowTargetKind']
export type WorkflowTargetRole = components['schemas']['WorkflowTargetRole']
export type RequestTypeFieldDef = components['schemas']['RequestTypeFieldDef']
export type RequestTypeSummary = components['schemas']['RequestTypeSummary']
export type RequestTypeDetail = components['schemas']['RequestTypeDetail']
export type AdminRequestTypeListResponse = components['schemas']['AdminRequestTypeListResponse']
export type CreateRequestTypeRequest = components['schemas']['CreateRequestTypeRequest']
export type UpdateRequestTypeRequest = components['schemas']['UpdateRequestTypeRequest']
export type WorkflowStep = components['schemas']['WorkflowStep']
export type WorkflowStepInput = components['schemas']['WorkflowStepInput']
export type WorkflowStepListResponse = components['schemas']['WorkflowStepListResponse']
export type ReplaceWorkflowStepsRequest = components['schemas']['ReplaceWorkflowStepsRequest']
export type RequestTypeListResponse = components['schemas']['RequestTypeListResponse']
export type PreviewChainResponse = components['schemas']['PreviewChainResponse']
export type RequestStatus = components['schemas']['RequestStatus']
export type StepInstance = components['schemas']['StepInstance']
export type WatcherItem = components['schemas']['WatcherItem']
export type WatcherListResponse = components['schemas']['WatcherListResponse']
export type CommentItem = components['schemas']['CommentItem']
export type CommentListResponse = components['schemas']['CommentListResponse']
export type RequestSummary = components['schemas']['RequestSummary']
export type PendingRequestItem = components['schemas']['PendingRequestItem']
export type RequestDetail = components['schemas']['RequestDetail']
export type RequestListResponse = components['schemas']['RequestListResponse']
export type PendingRequestListResponse = components['schemas']['PendingRequestListResponse']
export type DelegationItem = components['schemas']['DelegationItem']
export type DelegationListResponse = components['schemas']['DelegationListResponse']
export type NotificationItem = components['schemas']['NotificationItem']
export type NotificationListResponse = components['schemas']['NotificationListResponse']
export type UnreadCountResponse = components['schemas']['UnreadCountResponse']
export type AuditEventItem = components['schemas']['AuditEventItem']
export type AuditEventListResponse = components['schemas']['AuditEventListResponse']
export type OpsSummaryResponse = components['schemas']['OpsSummaryResponse']
export type ReminderSweepResponse = components['schemas']['ReminderSweepResponse']
export type DocListItem = components['schemas']['DocListItem']
export type DocListResponse = components['schemas']['DocListResponse']
export type DocContentResponse = components['schemas']['DocContentResponse']

export interface WorkflowListFilter {
  status?: RequestStatus
  search?: string
  limit?: number
  offset?: number
}

export interface CreateDraftPayload {
  request_type_id: string
  title: string
  amount_yen?: number | null
  details?: string
  field_values?: Record<string, unknown>
}

export interface UpdateDraftPayload {
  title: string
  amount_yen?: number | null
  details?: string
  field_values?: Record<string, unknown>
}

export interface ListAdminUsersFilter {
  department_id?: string
  department_tier?: DepartmentTier
  role?: string
  is_active?: boolean
  search?: string
  sort?: 'email' | '-email' | 'name' | '-name'
  limit?: number
  offset?: number
}

export interface ListPageFilter {
  search?: string
  sort?: 'code' | '-code' | 'name' | '-name'
  limit?: number
  offset?: number
}

export const BASE_DOCUMENT_TITLE = 'Ringi — 稟議システム'
export const CSRF_HEADER_NAME = 'X-CSRF-Token'
export const DEFAULT_REQUEST_TIMEOUT_MS = 20_000

export class ApiTimeoutError extends Error {
  readonly path: string
  readonly timeoutMs: number

  constructor(path: string, timeoutMs: number) {
    super(`Request to ${path} timed out after ${timeoutMs}ms`)
    this.name = 'TimeoutError'
    this.path = path
    this.timeoutMs = timeoutMs
  }
}

export function isQAEnvironment(meta: MetaResponse | null | undefined): boolean {
  return meta?.environment === 'qa'
}

export function formatDocumentTitle(
  baseTitle: string,
  meta: MetaResponse | null | undefined,
): string {
  return isQAEnvironment(meta) ? `${baseTitle} (QA)` : baseTitle
}

export async function fetchSystemMeta(fetchImpl: typeof fetch = fetch): Promise<MetaResponse> {
  const res = await fetchImpl('/api/v1/meta', {
    method: 'GET',
    credentials: 'same-origin',
    headers: { Accept: 'application/json' },
  })
  if (!res.ok) {
    throw new Error(`GET /api/v1/meta failed with status ${res.status}`)
  }
  return (await res.json()) as MetaResponse
}

export class ApiClientError extends Error {
  readonly status: number
  readonly code: string
  readonly reason: ErrorReason | null
  readonly details: readonly ErrorDetail[]
  readonly retryAfterSeconds: number | null

  constructor(
    status: number,
    code: string,
    message: string,
    details: readonly ErrorDetail[] = [],
    retryAfterSeconds: number | null = null,
    reason: ErrorReason | null = null,
  ) {
    super(message)
    this.name = 'ApiClientError'
    this.status = status
    this.code = code
    this.reason = reason
    this.details = details
    this.retryAfterSeconds = retryAfterSeconds
  }
}

export interface ApiClientOptions {
  fetchImpl?: typeof fetch
  getCsrfToken?: () => string | null
  onUnauthorized?: (path: string) => void
  timeoutMs?: number
}

function isMutatingMethod(method: string): boolean {
  const upper = method.toUpperCase()
  return upper === 'POST' || upper === 'PUT' || upper === 'PATCH' || upper === 'DELETE'
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function parseRetryAfter(headerValue: string | null): number | null {
  if (!headerValue) {
    return null
  }
  const trimmed = headerValue.trim()
  if (!/^\d+$/.test(trimmed)) {
    return null
  }
  const parsed = Number.parseInt(trimmed, 10)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : null
}

function parseErrorPayload(
  status: number,
  raw: unknown,
  retryAfterSeconds: number | null = null,
): ApiClientError {
  if (isRecord(raw) && isRecord(raw.error)) {
    const code = typeof raw.error.code === 'string' ? raw.error.code : `http_${status}`
    const reason = typeof raw.error.reason === 'string' ? (raw.error.reason as ErrorReason) : null
    const message =
      typeof raw.error.message === 'string' ? raw.error.message : `Request failed (${status})`
    const rawDetails = Array.isArray(raw.error.details) ? raw.error.details : []
    const details: ErrorDetail[] = []
    for (const item of rawDetails) {
      if (isRecord(item) && typeof item.field === 'string' && typeof item.message === 'string') {
        const detail: ErrorDetail = {
          field: item.field,
          reason: (typeof item.reason === 'string'
            ? item.reason
            : 'invalid_value') as ErrorDetail['reason'],
          message: item.message,
        }
        if (isRecord(item.params)) {
          detail.params = item.params as ErrorDetail['params']
        }
        details.push(detail)
      }
    }
    return new ApiClientError(status, code, message, details, retryAfterSeconds, reason)
  }
  if (isRecord(raw) && typeof raw.detail === 'string') {
    const code = typeof raw.type === 'string' ? raw.type : `http_${status}`
    return new ApiClientError(status, code, raw.detail, [], retryAfterSeconds)
  }
  return new ApiClientError(
    status,
    `http_${status}`,
    `Request failed with status ${status}`,
    [],
    retryAfterSeconds,
  )
}

export function createApiClient(options: ApiClientOptions = {}) {
  const getFetch = (): typeof fetch => options.fetchImpl ?? globalThis.fetch
  const getCsrf = (): string | null => (options.getCsrfToken ? options.getCsrfToken() : null)
  const timeoutMs = options.timeoutMs ?? DEFAULT_REQUEST_TIMEOUT_MS
  const notifyUnauthorized = (path: string): void => {
    options.onUnauthorized?.(path)
  }

  async function requestJson<TResponse>(
    method: 'GET' | 'POST' | 'PUT' | 'DELETE',
    path: string,
    body?: unknown,
    reqOptions: { notifyUnauthorized?: boolean } = {},
  ): Promise<TResponse> {
    const headers: Record<string, string> = {
      Accept: 'application/json',
    }
    if (body !== undefined) {
      headers['Content-Type'] = 'application/json'
    }
    if (isMutatingMethod(method)) {
      const token = getCsrf()
      if (token && token.trim() !== '') {
        headers[CSRF_HEADER_NAME] = token
      }
    }

    const controller = new AbortController()
    const timer = setTimeout(() => controller.abort(), timeoutMs)
    let res: Response
    try {
      res = await getFetch()(path, {
        method,
        credentials: 'same-origin',
        headers,
        body: body !== undefined ? JSON.stringify(body) : undefined,
        signal: controller.signal,
      })
    } catch (err) {
      if (err instanceof Error && err.name === 'AbortError') {
        throw new ApiTimeoutError(path, timeoutMs)
      }
      throw err
    } finally {
      clearTimeout(timer)
    }

    if (!res.ok) {
      let parsed: unknown = null
      try {
        parsed = await res.json()
      } catch {
        parsed = null
      }
      const apiErr = parseErrorPayload(
        res.status,
        parsed,
        parseRetryAfter(res.headers.get('Retry-After')),
      )
      if (res.status === 401 && reqOptions.notifyUnauthorized !== false) {
        notifyUnauthorized(path)
      }
      throw apiErr
    }

    if (res.status === 204) {
      return undefined as TResponse
    }
    try {
      return (await res.json()) as TResponse
    } catch {
      throw new ApiClientError(res.status, 'invalid_json', 'Server returned invalid JSON response')
    }
  }

  return {
    getMeta(): Promise<MetaResponse> {
      return requestJson<MetaResponse>('GET', '/api/v1/meta', undefined, {
        notifyUnauthorized: false,
      })
    },
    login(payload: LoginRequest): Promise<LoginChallengeResponse> {
      return requestJson<LoginChallengeResponse>('POST', '/api/v1/auth/login', payload, {
        notifyUnauthorized: false,
      })
    },
    verifyEmailOTP(payload: VerifyEmailOTPRequest): Promise<AuthCompleteResponse> {
      return requestJson<AuthCompleteResponse>('POST', '/api/v1/auth/2fa/email/verify', payload, {
        notifyUnauthorized: false,
      })
    },
    resendEmailOTP(): Promise<ResendEmailOTPResponse> {
      return requestJson<ResendEmailOTPResponse>('POST', '/api/v1/auth/2fa/email/resend')
    },
    beginPasskeyLogin(): Promise<WebAuthnOptionsResponse> {
      return requestJson<WebAuthnOptionsResponse>('POST', '/api/v1/auth/2fa/passkey/begin')
    },
    finishPasskeyLogin(payload: WebAuthnAssertionRequest): Promise<AuthCompleteResponse> {
      return requestJson<AuthCompleteResponse>('POST', '/api/v1/auth/2fa/passkey/finish', payload, {
        notifyUnauthorized: false,
      })
    },
    getMe(): Promise<AuthMeResponse> {
      return requestJson<AuthMeResponse>('GET', '/api/v1/auth/me', undefined, {
        notifyUnauthorized: false,
      })
    },
    logout(): Promise<void> {
      return requestJson<void>('DELETE', '/api/v1/auth/session', undefined, {
        notifyUnauthorized: false,
      })
    },
    updatePreferences(payload: UpdatePreferencesRequest): Promise<UserPreferencesResponse> {
      return requestJson<UserPreferencesResponse>('PUT', '/api/v1/auth/me/preferences', payload)
    },
    updatePassword(payload: UpdatePasswordRequest): Promise<void> {
      return requestJson<void>('PUT', '/api/v1/auth/me/password', payload)
    },
    listMyPasskeys(): Promise<PasskeyListResponse> {
      return requestJson<PasskeyListResponse>('GET', '/api/v1/auth/me/passkeys')
    },
    beginPasskeyRegistration(): Promise<WebAuthnOptionsResponse> {
      return requestJson<WebAuthnOptionsResponse>('POST', '/api/v1/auth/me/passkeys/begin')
    },
    finishPasskeyRegistration(payload: PasskeyRegistrationFinishRequest): Promise<PasskeyItem> {
      return requestJson<PasskeyItem>('POST', '/api/v1/auth/me/passkeys/finish', payload)
    },
    updateMyPasskeyLabel(
      passkeyId: string,
      payload: UpdatePasskeyLabelRequest,
    ): Promise<PasskeyItem> {
      return requestJson<PasskeyItem>(
        'PUT',
        `/api/v1/auth/me/passkeys/${encodeURIComponent(passkeyId)}`,
        payload,
      )
    },
    deleteMyPasskey(passkeyId: string): Promise<void> {
      return requestJson<void>(
        'DELETE',
        `/api/v1/auth/me/passkeys/${encodeURIComponent(passkeyId)}`,
      )
    },
    listAdminDepartments(filter: ListPageFilter = {}): Promise<AdminDepartmentListResponse> {
      const params = new URLSearchParams()
      if (filter.search) params.set('search', filter.search)
      if (filter.sort) params.set('sort', filter.sort)
      if (filter.limit !== undefined) params.set('limit', String(filter.limit))
      if (filter.offset !== undefined) params.set('offset', String(filter.offset))
      const qs = params.toString()
      return requestJson<AdminDepartmentListResponse>(
        'GET',
        qs ? `/api/v1/admin/departments?${qs}` : '/api/v1/admin/departments',
      )
    },
    createDepartment(payload: CreateDepartmentRequest): Promise<AdminDepartmentDetail> {
      return requestJson<AdminDepartmentDetail>('POST', '/api/v1/admin/departments', payload)
    },
    updateDepartment(
      departmentId: string,
      payload: UpdateDepartmentRequest,
    ): Promise<AdminDepartmentDetail> {
      return requestJson<AdminDepartmentDetail>(
        'PUT',
        `/api/v1/admin/departments/${encodeURIComponent(departmentId)}`,
        payload,
      )
    },
    deleteDepartment(departmentId: string): Promise<void> {
      return requestJson<void>(
        'DELETE',
        `/api/v1/admin/departments/${encodeURIComponent(departmentId)}`,
      )
    },
    getTierLabels(): Promise<TierLabelsResponse> {
      return requestJson<TierLabelsResponse>('GET', '/api/v1/tier-labels')
    },
    updateTierLabels(payload: UpdateTierLabelsRequest): Promise<TierLabelsResponse> {
      return requestJson<TierLabelsResponse>('PUT', '/api/v1/admin/tier-labels', payload)
    },
    listUserDirectory(filter: ListPageFilter = {}): Promise<UserDirectoryListResponse> {
      const params = new URLSearchParams()
      if (filter.search) params.set('search', filter.search)
      if (filter.limit !== undefined) params.set('limit', String(filter.limit))
      if (filter.offset !== undefined) params.set('offset', String(filter.offset))
      const qs = params.toString()
      return requestJson<UserDirectoryListResponse>(
        'GET',
        qs ? `/api/v1/users/directory?${qs}` : '/api/v1/users/directory',
      )
    },
    listAdminUsers(filter: ListAdminUsersFilter = {}): Promise<AdminUserListResponse> {
      const params = new URLSearchParams()
      if (filter.department_id) params.set('department_id', filter.department_id)
      if (filter.department_tier) params.set('department_tier', filter.department_tier)
      if (filter.role) params.set('role', filter.role)
      if (filter.is_active !== undefined) params.set('is_active', String(filter.is_active))
      if (filter.search) params.set('search', filter.search)
      if (filter.sort) params.set('sort', filter.sort)
      if (filter.limit !== undefined) params.set('limit', String(filter.limit))
      if (filter.offset !== undefined) params.set('offset', String(filter.offset))
      const qs = params.toString()
      return requestJson<AdminUserListResponse>(
        'GET',
        qs ? `/api/v1/admin/users?${qs}` : '/api/v1/admin/users',
      )
    },
    createAdminUser(payload: CreateUserRequest): Promise<AdminUserDetail> {
      return requestJson<AdminUserDetail>('POST', '/api/v1/admin/users', payload)
    },
    updateAdminUser(userId: string, payload: UpdateUserRequest): Promise<AdminUserDetail> {
      return requestJson<AdminUserDetail>(
        'PUT',
        `/api/v1/admin/users/${encodeURIComponent(userId)}`,
        payload,
      )
    },
    deactivateAdminUser(userId: string): Promise<void> {
      return requestJson<void>('DELETE', `/api/v1/admin/users/${encodeURIComponent(userId)}`)
    },
    replaceUserRoles(userId: string, payload: ReplaceUserRolesRequest): Promise<AdminUserDetail> {
      return requestJson<AdminUserDetail>(
        'PUT',
        `/api/v1/admin/users/${encodeURIComponent(userId)}/roles`,
        payload,
      )
    },
    revokeUserSessions(userId: string): Promise<RevokeCountResponse> {
      return requestJson<RevokeCountResponse>(
        'DELETE',
        `/api/v1/admin/users/${encodeURIComponent(userId)}/sessions`,
      )
    },
    resetUserPasskeys(userId: string): Promise<RevokeCountResponse> {
      return requestJson<RevokeCountResponse>(
        'DELETE',
        `/api/v1/admin/users/${encodeURIComponent(userId)}/passkeys`,
      )
    },
    listPermissions(): Promise<PermissionListResponse> {
      return requestJson<PermissionListResponse>('GET', '/api/v1/admin/rbac/permissions')
    },
    listRoles(filter: ListPageFilter = {}): Promise<RoleListResponse> {
      const params = new URLSearchParams()
      if (filter.search) params.set('search', filter.search)
      if (filter.sort) params.set('sort', filter.sort)
      if (filter.limit !== undefined) params.set('limit', String(filter.limit))
      if (filter.offset !== undefined) params.set('offset', String(filter.offset))
      const qs = params.toString()
      return requestJson<RoleListResponse>(
        'GET',
        qs ? `/api/v1/admin/rbac/roles?${qs}` : '/api/v1/admin/rbac/roles',
      )
    },
    createRole(payload: CreateRoleRequest): Promise<RoleDetail> {
      return requestJson<RoleDetail>('POST', '/api/v1/admin/rbac/roles', payload)
    },
    updateRole(roleId: string, payload: UpdateRoleRequest): Promise<RoleDetail> {
      return requestJson<RoleDetail>(
        'PUT',
        `/api/v1/admin/rbac/roles/${encodeURIComponent(roleId)}`,
        payload,
      )
    },
    deleteRole(roleId: string): Promise<void> {
      return requestJson<void>('DELETE', `/api/v1/admin/rbac/roles/${encodeURIComponent(roleId)}`)
    },
    listAdminRequestTypes(filter: ListPageFilter = {}): Promise<AdminRequestTypeListResponse> {
      const params = new URLSearchParams()
      if (filter.search) params.set('search', filter.search)
      if (filter.sort) params.set('sort', filter.sort)
      if (filter.limit !== undefined) params.set('limit', String(filter.limit))
      if (filter.offset !== undefined) params.set('offset', String(filter.offset))
      const qs = params.toString()
      return requestJson<AdminRequestTypeListResponse>(
        'GET',
        qs ? `/api/v1/admin/request-types?${qs}` : '/api/v1/admin/request-types',
      )
    },
    getAdminRequestType(typeId: string): Promise<RequestTypeDetail> {
      return requestJson<RequestTypeDetail>(
        'GET',
        `/api/v1/admin/request-types/${encodeURIComponent(typeId)}`,
      )
    },
    createRequestType(payload: CreateRequestTypeRequest): Promise<RequestTypeDetail> {
      return requestJson<RequestTypeDetail>('POST', '/api/v1/admin/request-types', payload)
    },
    updateRequestType(
      typeId: string,
      payload: UpdateRequestTypeRequest,
    ): Promise<RequestTypeDetail> {
      return requestJson<RequestTypeDetail>(
        'PUT',
        `/api/v1/admin/request-types/${encodeURIComponent(typeId)}`,
        payload,
      )
    },
    deleteRequestType(typeId: string): Promise<void> {
      return requestJson<void>(
        'DELETE',
        `/api/v1/admin/request-types/${encodeURIComponent(typeId)}`,
      )
    },
    getRequestTypeSteps(typeId: string): Promise<WorkflowStepListResponse> {
      return requestJson<WorkflowStepListResponse>(
        'GET',
        `/api/v1/admin/request-types/${encodeURIComponent(typeId)}/steps`,
      )
    },
    replaceRequestTypeSteps(
      typeId: string,
      payload: ReplaceWorkflowStepsRequest,
    ): Promise<WorkflowStepListResponse> {
      return requestJson<WorkflowStepListResponse>(
        'PUT',
        `/api/v1/admin/request-types/${encodeURIComponent(typeId)}/steps`,
        payload,
      )
    },
    listRequestTypes(
      filter: { search?: string; limit?: number; offset?: number } = {},
    ): Promise<RequestTypeListResponse> {
      const qs = new URLSearchParams()
      if (filter.search) qs.set('search', filter.search)
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<RequestTypeListResponse>('GET', `/api/v1/request-types${suffix}`)
    },
    previewRequestTypeChain(
      typeId: string,
      payload: { amount_yen?: number | null },
    ): Promise<PreviewChainResponse> {
      return requestJson<PreviewChainResponse>(
        'POST',
        `/api/v1/request-types/${encodeURIComponent(typeId)}/preview-chain`,
        payload,
      )
    },
    listPendingDashboard(
      filter: { limit?: number; offset?: number } = {},
    ): Promise<PendingRequestListResponse> {
      const qs = new URLSearchParams()
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<PendingRequestListResponse>('GET', `/api/v1/dashboard/pending${suffix}`)
    },
    listMyRequests(filter: WorkflowListFilter = {}): Promise<RequestListResponse> {
      const qs = new URLSearchParams()
      if (filter.status) qs.set('status', filter.status)
      if (filter.search) qs.set('search', filter.search)
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<RequestListResponse>('GET', `/api/v1/requests${suffix}`)
    },
    listWatchedRequests(filter: WorkflowListFilter = {}): Promise<RequestListResponse> {
      const qs = new URLSearchParams()
      if (filter.status) qs.set('status', filter.status)
      if (filter.search) qs.set('search', filter.search)
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<RequestListResponse>('GET', `/api/v1/requests/watched${suffix}`)
    },
    listDepartmentRequests(filter: WorkflowListFilter = {}): Promise<RequestListResponse> {
      const qs = new URLSearchParams()
      if (filter.status) qs.set('status', filter.status)
      if (filter.search) qs.set('search', filter.search)
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<RequestListResponse>('GET', `/api/v1/requests/department${suffix}`)
    },
    getRequestDetail(requestId: string): Promise<RequestDetail> {
      return requestJson<RequestDetail>('GET', `/api/v1/requests/${encodeURIComponent(requestId)}`)
    },
    getRequestPrint(requestId: string): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'GET',
        `/api/v1/requests/${encodeURIComponent(requestId)}/print`,
      )
    },
    createRequestDraft(payload: CreateDraftPayload): Promise<RequestDetail> {
      return requestJson<RequestDetail>('POST', '/api/v1/requests', payload)
    },
    updateRequestDraft(requestId: string, payload: UpdateDraftPayload): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'PUT',
        `/api/v1/requests/${encodeURIComponent(requestId)}`,
        payload,
      )
    },
    deleteRequestDraft(requestId: string): Promise<void> {
      return requestJson<void>('DELETE', `/api/v1/requests/${encodeURIComponent(requestId)}`)
    },
    submitRequest(requestId: string): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/submit`,
      )
    },
    resubmitRequest(requestId: string, payload: UpdateDraftPayload): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/resubmit`,
        payload,
      )
    },
    withdrawRequest(requestId: string, reason: string): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/withdraw`,
        { reason },
      )
    },
    approveRequestStep(requestId: string, stepId: string, comment = ''): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/steps/${encodeURIComponent(stepId)}/approve`,
        { comment },
      )
    },
    returnRequestStep(requestId: string, stepId: string, comment: string): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/steps/${encodeURIComponent(stepId)}/return`,
        { comment },
      )
    },
    rejectRequestStep(requestId: string, stepId: string, comment: string): Promise<RequestDetail> {
      return requestJson<RequestDetail>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/steps/${encodeURIComponent(stepId)}/reject`,
        { comment },
      )
    },
    listRequestWatchers(requestId: string): Promise<WatcherListResponse> {
      return requestJson<WatcherListResponse>(
        'GET',
        `/api/v1/requests/${encodeURIComponent(requestId)}/watchers`,
      )
    },
    addRequestWatcher(requestId: string, userId: string): Promise<WatcherListResponse> {
      return requestJson<WatcherListResponse>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/watchers`,
        { user_id: userId },
      )
    },
    removeRequestWatcher(requestId: string, userId: string): Promise<void> {
      return requestJson<void>(
        'DELETE',
        `/api/v1/requests/${encodeURIComponent(requestId)}/watchers/${encodeURIComponent(userId)}`,
      )
    },
    listRequestComments(
      requestId: string,
      filter: { limit?: number; offset?: number } = {},
    ): Promise<CommentListResponse> {
      const qs = new URLSearchParams()
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<CommentListResponse>(
        'GET',
        `/api/v1/requests/${encodeURIComponent(requestId)}/comments${suffix}`,
      )
    },
    createRequestComment(requestId: string, body: string): Promise<CommentItem> {
      return requestJson<CommentItem>(
        'POST',
        `/api/v1/requests/${encodeURIComponent(requestId)}/comments`,
        { body },
      )
    },
    listDelegations(
      filter: { limit?: number; offset?: number } = {},
    ): Promise<DelegationListResponse> {
      const qs = new URLSearchParams()
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<DelegationListResponse>('GET', `/api/v1/delegations${suffix}`)
    },
    createDelegation(payload: {
      principal_id?: string
      delegate_id: string
      starts_at: string
      ends_at: string
      reason?: string
    }): Promise<DelegationItem> {
      return requestJson<DelegationItem>('POST', '/api/v1/delegations', payload)
    },
    revokeDelegation(delegationId: string): Promise<void> {
      return requestJson<void>('DELETE', `/api/v1/delegations/${encodeURIComponent(delegationId)}`)
    },
    listNotifications(
      filter: { unread_only?: boolean; limit?: number; offset?: number } = {},
    ): Promise<NotificationListResponse> {
      const qs = new URLSearchParams()
      if (filter.unread_only) qs.set('unread_only', 'true')
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<NotificationListResponse>('GET', `/api/v1/notifications${suffix}`)
    },
    getUnreadNotificationCount(): Promise<UnreadCountResponse> {
      return requestJson<UnreadCountResponse>('GET', '/api/v1/notifications/unread-count')
    },
    markNotificationRead(notificationId: string): Promise<void> {
      return requestJson<void>(
        'PUT',
        `/api/v1/notifications/${encodeURIComponent(notificationId)}/read`,
      )
    },
    markAllNotificationsRead(): Promise<UnreadCountResponse> {
      return requestJson<UnreadCountResponse>('PUT', '/api/v1/notifications/read-all')
    },
    listAuditEvents(
      filter: {
        event_type?: string
        entity_type?: string
        limit?: number
        offset?: number
      } = {},
    ): Promise<AuditEventListResponse> {
      const qs = new URLSearchParams()
      if (filter.event_type) qs.set('event_type', filter.event_type)
      if (filter.entity_type) qs.set('entity_type', filter.entity_type)
      if (typeof filter.limit === 'number') qs.set('limit', String(filter.limit))
      if (typeof filter.offset === 'number') qs.set('offset', String(filter.offset))
      const suffix = qs.toString() ? `?${qs.toString()}` : ''
      return requestJson<AuditEventListResponse>('GET', `/api/v1/admin/audit-events${suffix}`)
    },
    getOpsSummary(): Promise<OpsSummaryResponse> {
      return requestJson<OpsSummaryResponse>('GET', '/api/v1/admin/ops/summary')
    },
    triggerReminderSweep(): Promise<ReminderSweepResponse> {
      return requestJson<ReminderSweepResponse>('POST', '/api/v1/admin/ops/reminders/sweep')
    },
    listAdminDocs(lang: 'en' | 'jp'): Promise<DocListResponse> {
      return requestJson<DocListResponse>(
        'GET',
        `/api/v1/admin/docs?lang=${encodeURIComponent(lang)}`,
      )
    },
    getAdminDocContent(lang: 'en' | 'jp', path: string): Promise<DocContentResponse> {
      return requestJson<DocContentResponse>(
        'GET',
        `/api/v1/admin/docs/content?lang=${encodeURIComponent(lang)}&path=${encodeURIComponent(path)}`,
      )
    },
  }
}

export type ApiClient = ReturnType<typeof createApiClient>

let csrfTokenGetter: () => string | null = () => null
let unauthorizedHandler: ((path: string) => void) | null = null

export function bindDefaultCsrfTokenGetter(getter: () => string | null): void {
  csrfTokenGetter = getter
}

export function bindDefaultUnauthorizedHandler(handler: ((path: string) => void) | null): void {
  unauthorizedHandler = handler
}

export const defaultApiClient: ApiClient = createApiClient({
  getCsrfToken: () => csrfTokenGetter(),
  onUnauthorized: (path) => unauthorizedHandler?.(path),
})

let activeApiClient: ApiClient = defaultApiClient

export function setActiveApiClient(client: ApiClient): void {
  activeApiClient = client
}

export function getActiveApiClient(): ApiClient {
  return activeApiClient
}
