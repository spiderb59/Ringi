import type { paths } from './schema'

export type MetaResponse =
  paths['/api/v1/meta']['get']['responses']['200']['content']['application/json']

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
