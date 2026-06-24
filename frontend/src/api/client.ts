import axios, { AxiosError } from 'axios'
import { ApiError } from '../types/api'

// ── Public API client (/api/v1) ─────────────────────────────────────────────
// Used by both TMA (survey) and web (catalogue). 120s timeout for LLM calls.
const publicApi = axios.create({
  baseURL: '/api/v1',
  timeout: 120_000,
  headers: { 'Content-Type': 'application/json' },
})

// Attach Telegram initData when running inside the Mini App
publicApi.interceptors.request.use((config) => {
  const initData = window.Telegram?.WebApp?.initData
  if (initData) {
    config.headers['X-Telegram-Init-Data'] = initData
  }
  return config
})

// ── Web marketplace client (/api/web) ────────────────────────────────────────
// JWT Bearer token from localStorage. 30s timeout.
const webApi = axios.create({
  baseURL: '/api/web',
  timeout: 30_000,
  headers: { 'Content-Type': 'application/json' },
})

webApi.interceptors.request.use((config) => {
  const token = localStorage.getItem('jwt_token')
  if (token) {
    config.headers['Authorization'] = `Bearer ${token}`
  }
  return config
})

webApi.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err instanceof AxiosError && err.response?.status === 401) {
      localStorage.removeItem('jwt_token')
      localStorage.removeItem('tg_user')
      window.dispatchEvent(new Event('auth:logout'))
    }
    return Promise.reject(err)
  },
)

// ── Error normalisation ──────────────────────────────────────────────────────
function toApiError(err: unknown): never {
  if (err instanceof AxiosError) {
    const data = err.response?.data as Record<string, unknown> | undefined
    const detail = data?.detail ?? data?.error ?? data?.message
    const message = typeof detail === 'string' ? detail : `Ошибка ${err.response?.status ?? 0}`
    throw new ApiError(message, err.response?.status ?? 0)
  }
  throw err
}

// ── Public request (/api/v1) ─────────────────────────────────────────────────
export async function request<T>(
  path: string,
  options: { method?: string; body?: unknown } = {},
): Promise<T> {
  try {
    const { data } = await publicApi.request<T>({
      url: path,
      method: options.method ?? 'GET',
      data: options.body,
    })
    return data
  } catch (err) {
    return toApiError(err)
  }
}

// ── Protected web request (/api/web) ─────────────────────────────────────────
export async function webRequest<T>(
  path: string,
  options: { method?: string; body?: unknown } = {},
): Promise<T> {
  try {
    const res = await webApi.request<T>({
      url: path,
      method: options.method ?? 'GET',
      data: options.body,
    })
    if (res.status === 204) return undefined as T
    return res.data
  } catch (err) {
    return toApiError(err)
  }
}
