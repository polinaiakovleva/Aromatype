import { webRequest } from './client'
import type { TelegramUser } from '../types/api'

interface AuthResponse {
  token: string
  telegram_id: number
}

export function telegramLogin(user: TelegramUser): Promise<AuthResponse> {
  // Convert all fields to strings — that's how the Telegram Login Widget sends them
  const fields: Record<string, string> = {}
  for (const [k, v] of Object.entries(user)) {
    if (v !== undefined && v !== null) {
      fields[k] = String(v)
    }
  }
  return webRequest<AuthResponse>('/auth/telegram', {
    method: 'POST',
    body: fields,
  })
}
