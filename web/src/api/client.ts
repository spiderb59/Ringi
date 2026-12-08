import type { paths } from './schema'

export type MetaResponse =
  paths['/api/v1/meta']['get']['responses']['200']['content']['application/json']

export const BASE_DOCUMENT_TITLE = 'Ringi — 稟議システム'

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
