import { webRequest } from './client'
import type { TelegramUser } from '../types/api'

interface AuthResponse {
  token: string
  telegram_id: number
}

/**
 * Verify Telegram Login Widget data with the backend and get a JWT.
 * Accepts either a TelegramUser object (from data-onauth callback)
 * or a Record<string, string> (from URL params after data-auth-url redirect).
 * All values are stringified before sending — the backend expects strings.
 */
export function telegramLogin(user: TelegramUser | Record<string, string>): Promise<AuthResponse> {
  const fields: Record<string, string> = {}
  for (const [k, v] of Object.entries(user)) {
    if (v !== undefined && v !== null && v !== '') {
      fields[k] = String(v)
    }
  }
  return webRequest<AuthResponse>('/auth/telegram', {
    method: 'POST',
    body: fields,
  })
}
