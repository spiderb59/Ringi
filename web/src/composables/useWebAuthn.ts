export type WebAuthnFailureKind =
  | 'cancelled'
  | 'already_registered'
  | 'security_error'
  | 'unsupported'
  | 'failed'

export class WebAuthnCeremonyError extends Error {
  readonly kind: WebAuthnFailureKind

  constructor(kind: WebAuthnFailureKind, message: string) {
    super(message)
    this.name = 'WebAuthnCeremonyError'
    this.kind = kind
  }
}

function isObjectRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export function base64UrlToArrayBuffer(input: string): ArrayBuffer {
  const normalized = input.replace(/-/g, '+').replace(/_/g, '/')
  const remainder = normalized.length % 4
  const padded = remainder === 0 ? normalized : normalized + '='.repeat(4 - remainder)
  const binary = globalThis.atob(padded)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i)
  }
  return bytes.buffer
}

export function arrayBufferToBase64Url(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)
  let binary = ''
  for (let i = 0; i < bytes.byteLength; i += 1) {
    binary += String.fromCharCode(bytes[i] ?? 0)
  }
  return globalThis.btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '')
}

export function isWebAuthnSupported(): boolean {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') {
    return false
  }
  if (typeof window.PublicKeyCredential === 'undefined') {
    return false
  }
  const creds = navigator.credentials
  return Boolean(creds && typeof creds.create === 'function' && typeof creds.get === 'function')
}

function unwrapPublicKeyPayload(optionsWrapper: Record<string, unknown>): Record<string, unknown> {
  if (isObjectRecord(optionsWrapper.publicKey)) {
    return optionsWrapper.publicKey
  }
  return optionsWrapper
}

function parseCredentialDescriptors(raw: unknown): PublicKeyCredentialDescriptor[] | undefined {
  if (!Array.isArray(raw)) {
    return undefined
  }
  const descriptors: PublicKeyCredentialDescriptor[] = []
  for (const item of raw) {
    if (!isObjectRecord(item) || typeof item.id !== 'string') {
      continue
    }
    const transports = Array.isArray(item.transports)
      ? item.transports.filter((tr): tr is AuthenticatorTransport => typeof tr === 'string')
      : undefined
    descriptors.push({
      type: 'public-key',
      id: base64UrlToArrayBuffer(item.id),
      ...(transports ? { transports } : {}),
    })
  }
  return descriptors
}

export function parseCreationOptions(
  optionsWrapper: Record<string, unknown>,
): PublicKeyCredentialCreationOptions {
  const pk = unwrapPublicKeyPayload(optionsWrapper)
  if (typeof pk.challenge !== 'string') {
    throw new WebAuthnCeremonyError('failed', 'Missing WebAuthn creation challenge')
  }
  if (!isObjectRecord(pk.rp) || typeof pk.rp.name !== 'string') {
    throw new WebAuthnCeremonyError('failed', 'Missing WebAuthn relying party metadata')
  }
  if (
    !isObjectRecord(pk.user) ||
    typeof pk.user.id !== 'string' ||
    typeof pk.user.name !== 'string' ||
    typeof pk.user.displayName !== 'string'
  ) {
    throw new WebAuthnCeremonyError('failed', 'Missing WebAuthn user metadata')
  }

  const pubKeyCredParams: PublicKeyCredentialParameters[] = []
  if (Array.isArray(pk.pubKeyCredParams)) {
    for (const param of pk.pubKeyCredParams) {
      if (isObjectRecord(param) && param.type === 'public-key' && typeof param.alg === 'number') {
        pubKeyCredParams.push({ type: 'public-key', alg: param.alg })
      }
    }
  }

  const rp: PublicKeyCredentialRpEntity = {
    name: pk.rp.name,
    ...(typeof pk.rp.id === 'string' ? { id: pk.rp.id } : {}),
  }

  const user: PublicKeyCredentialUserEntity = {
    id: base64UrlToArrayBuffer(pk.user.id),
    name: pk.user.name,
    displayName: pk.user.displayName,
  }

  const excludeCredentials = parseCredentialDescriptors(pk.excludeCredentials)
  const authenticatorSelection = isObjectRecord(pk.authenticatorSelection)
    ? (pk.authenticatorSelection as AuthenticatorSelectionCriteria)
    : undefined

  return {
    challenge: base64UrlToArrayBuffer(pk.challenge),
    rp,
    user,
    pubKeyCredParams,
    ...(typeof pk.timeout === 'number' ? { timeout: pk.timeout } : {}),
    ...(typeof pk.attestation === 'string'
      ? { attestation: pk.attestation as AttestationConveyancePreference }
      : {}),
    ...(excludeCredentials ? { excludeCredentials } : {}),
    ...(authenticatorSelection ? { authenticatorSelection } : {}),
  }
}

export function parseRequestOptions(
  optionsWrapper: Record<string, unknown>,
): PublicKeyCredentialRequestOptions {
  const pk = unwrapPublicKeyPayload(optionsWrapper)
  if (typeof pk.challenge !== 'string') {
    throw new WebAuthnCeremonyError('failed', 'Missing WebAuthn assertion challenge')
  }

  const allowCredentials = parseCredentialDescriptors(pk.allowCredentials)

  return {
    challenge: base64UrlToArrayBuffer(pk.challenge),
    ...(typeof pk.rpId === 'string' ? { rpId: pk.rpId } : {}),
    ...(typeof pk.timeout === 'number' ? { timeout: pk.timeout } : {}),
    ...(typeof pk.userVerification === 'string'
      ? { userVerification: pk.userVerification as UserVerificationRequirement }
      : {}),
    ...(allowCredentials ? { allowCredentials } : {}),
  }
}

export function serializeCreationCredential(cred: PublicKeyCredential): Record<string, unknown> {
  const response = cred.response as AuthenticatorAttestationResponse
  const transports =
    typeof response.getTransports === 'function' ? response.getTransports() : ([] as string[])

  const payload: Record<string, unknown> = {
    id: cred.id,
    rawId: arrayBufferToBase64Url(cred.rawId),
    type: cred.type,
    response: {
      clientDataJSON: arrayBufferToBase64Url(response.clientDataJSON),
      attestationObject: arrayBufferToBase64Url(response.attestationObject),
      transports,
    },
  }
  if (typeof cred.authenticatorAttachment === 'string') {
    payload.authenticatorAttachment = cred.authenticatorAttachment
  }
  return payload
}

export function serializeAssertionCredential(cred: PublicKeyCredential): Record<string, unknown> {
  const response = cred.response as AuthenticatorAssertionResponse
  const responsePayload: Record<string, unknown> = {
    clientDataJSON: arrayBufferToBase64Url(response.clientDataJSON),
    authenticatorData: arrayBufferToBase64Url(response.authenticatorData),
    signature: arrayBufferToBase64Url(response.signature),
  }
  if (response.userHandle && response.userHandle.byteLength > 0) {
    responsePayload.userHandle = arrayBufferToBase64Url(response.userHandle)
  }

  const payload: Record<string, unknown> = {
    id: cred.id,
    rawId: arrayBufferToBase64Url(cred.rawId),
    type: cred.type,
    response: responsePayload,
  }
  if (typeof cred.authenticatorAttachment === 'string') {
    payload.authenticatorAttachment = cred.authenticatorAttachment
  }
  return payload
}

export function classifyWebAuthnError(err: unknown): WebAuthnFailureKind {
  if (err instanceof WebAuthnCeremonyError) {
    return err.kind
  }
  if (err instanceof Error) {
    if (err.name === 'NotAllowedError' || err.name === 'AbortError') {
      return 'cancelled'
    }
    if (err.name === 'InvalidStateError') {
      return 'already_registered'
    }
    if (err.name === 'SecurityError') {
      return 'security_error'
    }
  }
  return 'failed'
}

export async function runBrowserPasskeyRegistration(
  optionsWrapper: Record<string, unknown>,
): Promise<Record<string, unknown>> {
  if (!isWebAuthnSupported()) {
    throw new WebAuthnCeremonyError('unsupported', 'WebAuthn is not supported in this browser')
  }
  const publicKey = parseCreationOptions(optionsWrapper)
  let created: Credential | null = null
  try {
    created = await navigator.credentials.create({ publicKey })
  } catch (err) {
    throw new WebAuthnCeremonyError(
      classifyWebAuthnError(err),
      err instanceof Error ? err.message : 'Passkey registration ceremony failed',
    )
  }
  if (!created || created.type !== 'public-key') {
    throw new WebAuthnCeremonyError('failed', 'No public-key credential returned')
  }
  return serializeCreationCredential(created as PublicKeyCredential)
}

export async function runBrowserPasskeyAssertion(
  optionsWrapper: Record<string, unknown>,
): Promise<Record<string, unknown>> {
  if (!isWebAuthnSupported()) {
    throw new WebAuthnCeremonyError('unsupported', 'WebAuthn is not supported in this browser')
  }
  const publicKey = parseRequestOptions(optionsWrapper)
  let asserted: Credential | null = null
  try {
    asserted = await navigator.credentials.get({ publicKey })
  } catch (err) {
    throw new WebAuthnCeremonyError(
      classifyWebAuthnError(err),
      err instanceof Error ? err.message : 'Passkey assertion ceremony failed',
    )
  }
  if (!asserted || asserted.type !== 'public-key') {
    throw new WebAuthnCeremonyError('failed', 'No public-key assertion returned')
  }
  return serializeAssertionCredential(asserted as PublicKeyCredential)
}
