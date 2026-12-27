import type { RouteLocationRaw } from 'vue-router'

type UserLike = { readonly permissions?: readonly string[] } | null | undefined

/**
 * Validates an internal redirect target, rejecting open-redirect vectors
 * (protocol-relative URLs, backslashes, schemes, control chars, and auth pages).
 */
export function sanitizeRedirect(raw: unknown): string | null {
  if (typeof raw !== 'string') return null
  if (!raw.startsWith('/') || raw.startsWith('//')) return null
  if (raw.includes('\\')) return null
  for (let i = 0; i < raw.length; i++) {
    const code = raw.charCodeAt(i)
    if (code < 0x20 || code === 0x7f) return null
  }
  const pathOnly = raw.split(/[?#]/, 1)[0] ?? ''
  if (pathOnly.includes(':')) return null
  if (
    pathOnly === '/login' ||
    pathOnly === '/login/2fa' ||
    pathOnly.startsWith('/login/')
  ) {
    return null
  }
  return raw
}

/**
 * Returns the role-aware default landing route for an authenticated user:
 * first allowed admin section (departments, users, roles), otherwise account security.
 */
export function landingRoute(user: UserLike): RouteLocationRaw {
  const perms = user?.permissions ?? []
  if (perms.includes('departments:manage')) {
    return { name: 'admin-departments' }
  }
  if (perms.includes('users:manage') || perms.includes('users:manage_2fa')) {
    return { name: 'admin-users' }
  }
  if (perms.includes('rbac:manage')) {
    return { name: 'admin-roles' }
  }
  return { name: 'account-security' }
}

/**
 * Builds the /login route preserving a safe deep-link `redirect` query parameter.
 * Exported for reuse by session-expiry handling (B4).
 */
export function loginRedirectLocation(to: { fullPath?: string }): RouteLocationRaw {
  const safe = sanitizeRedirect(to.fullPath)
  if (!safe || safe === '/') {
    return { name: 'login' }
  }
  return { name: 'login', query: { redirect: safe } }
}

/**
 * Resolves the post-authentication destination: safe redirect target or role-aware landing.
 */
export function postLoginLocation(redirectParam: unknown, user: UserLike): RouteLocationRaw {
  const safe = sanitizeRedirect(redirectParam)
  return safe ?? landingRoute(user)
}
