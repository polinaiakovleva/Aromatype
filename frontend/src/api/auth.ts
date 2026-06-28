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
export interface TMAAuthResponse {
  token: string
  telegram_id: number
  first_name: string
  last_name?: string
  username?: string
  photo_url?: string
}

/**
 * Exchange TMA initData (window.Telegram.WebApp.initData) for a JWT.
 * Used for seamless auth when opening the shop from the Mini App.
 */
export function tmaLogin(initData: string): Promise<TMAAuthResponse> {
  return webRequest<TMAAuthResponse>('/auth/tma', {
    method: 'POST',
    body: { init_data: initData },
  })
}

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
