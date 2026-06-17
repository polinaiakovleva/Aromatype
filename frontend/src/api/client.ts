import { ApiError } from '../types/api'
import { mockSurvey } from './mocks/survey'

const USE_MOCK = false
const BASE_URL = '/api/v1'

type MockHandler = (path: string, options: RequestInit) => Promise<unknown>

const MOCKS: Record<string, MockHandler> = {
  'POST /survey': (_path, opts) =>
    mockSurvey(JSON.parse(typeof opts.body === 'string' ? opts.body : '{}')),
}

/**
 * @param path — путь относительно BASE_URL, например '/survey'
 * @param options — стандартный RequestInit
 */
export async function request(path: string, options: RequestInit = {}): Promise<unknown> {
  if (USE_MOCK) {
    const key = `${options.method ?? 'GET'} ${path}`
    const handler = MOCKS[key]
    if (!handler) throw new ApiError(`Mock не найден: ${key}`, 0)
    return handler(path, options)
  }

  const controller = new AbortController()
  const timeoutId = setTimeout(() => controller.abort(), 120_000)

  try {
    const res = await fetch(`${BASE_URL}${path}`, {
      headers: {
        'Content-Type': 'application/json',
        'X-Telegram-Init-Data': window.Telegram?.WebApp?.initData ?? '',
        ...(options.headers ?? {}),
      },
      signal: controller.signal,
      ...options,
    })

    clearTimeout(timeoutId)

    if (!res.ok) {
      let message = `Ошибка ${res.status}`
      try {
        const body = await res.json() as Record<string, unknown>
        const extracted = body['detail'] ?? body['error'] ?? body['message']
        if (typeof extracted === 'string') message = extracted
      } catch {
        // тело не JSON — оставляем fallback
      }
      throw new ApiError(message, res.status)
    }

    return res.json()
  } catch (err) {
    clearTimeout(timeoutId)
    if (err instanceof Error && err.name === 'AbortError') {
      throw new ApiError('Запрос занял слишком долго. Попробуй ещё раз.', 0)
    }
    throw err
  }
}
