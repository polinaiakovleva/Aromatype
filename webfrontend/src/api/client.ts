import { ApiError } from '../types/api'

const PUBLIC_BASE = '/api/v1'
const WEB_BASE = '/api/web'

function getJWT(): string {
  return localStorage.getItem('jwt_token') ?? ''
}

async function doFetch<T>(url: string, options: RequestInit): Promise<T> {
  const controller = new AbortController()
  const timeoutId = setTimeout(() => controller.abort(), 30_000)

  try {
    const res = await fetch(url, { signal: controller.signal, ...options })
    clearTimeout(timeoutId)

    if (!res.ok) {
      let message = `Ошибка ${res.status}`
      try {
        const body = (await res.json()) as Record<string, unknown>
        const extracted = body['detail'] ?? body['error'] ?? body['message']
        if (typeof extracted === 'string') message = extracted
      } catch { /* тело не JSON */ }
      throw new ApiError(message, res.status)
    }

    if (res.status === 204) return undefined as T
    return res.json() as Promise<T>
  } catch (err) {
    clearTimeout(timeoutId)
    if (err instanceof Error && err.name === 'AbortError') {
      throw new ApiError('Запрос занял слишком долго. Попробуй ещё раз.', 0)
    }
    throw err
  }
}

/** Публичные запросы — каталог, без авторизации (/api/v1) */
export function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  return doFetch<T>(`${PUBLIC_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json', ...(options.headers ?? {}) },
    ...options,
  })
}

/** Защищённые запросы веб-маркетплейса — JWT Bearer (/api/web) */
export function webRequest<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getJWT()
  return doFetch<T>(`${WEB_BASE}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(options.headers ?? {}),
    },
    ...options,
  })
}
