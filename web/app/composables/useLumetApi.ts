export interface ApiEnvelopeError {
  error?: string | Record<string, string>
}

export function useLumetApi() {
  const config = useRuntimeConfig()
  const baseUrl = (config.public.apiBase as string) || '/v1'
  const tokenCookie = useCookie<string | null>('lumet_token', {
    sameSite: 'strict',
    secure: import.meta.env.PROD,
  })

  async function request<T>(path: string, opts: RequestInit & { query?: Record<string, string | number | undefined> } = {}): Promise<T> {
    const url = new URL(`${baseUrl}${path}`, window.location.origin)
    if (opts.query) {
      for (const [k, v] of Object.entries(opts.query)) {
        if (v !== undefined && v !== '') url.searchParams.set(k, String(v))
      }
    }
    const headers = new Headers(opts.headers)
    headers.set('Accept', 'application/json')
    if (opts.body && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json')
    }
    if (tokenCookie.value) {
      headers.set('Authorization', `Bearer ${tokenCookie.value}`)
    }
    const res = await fetch(url.toString(), { ...opts, headers })
    if (!res.ok) {
      const errBody = (await res.json().catch(() => ({}))) as ApiEnvelopeError
      const msg = typeof errBody.error === 'string' ? errBody.error : `Request failed (${res.status})`
      throw Object.assign(new Error(msg), { status: res.status, fields: errBody.error })
    }
    if (res.status === 204) return undefined as T
    return (await res.json()) as T
  }

  return { request, tokenCookie }
}
