import { webRequest } from './client'
import type { TelegramUser } from '../types/api'

interface AuthResponse {
  token: string
  telegram_id: number
}

/**
 * Отправляет данные Telegram Login Widget на бэк.
 * Бэк верифицирует подпись и возвращает JWT токен.
 */
export function telegramLogin(user: TelegramUser): Promise<AuthResponse> {
  // Конвертируем все поля в строки — так их отправляет Telegram Widget
  const fields: Record<string, string> = {}
  for (const [k, v] of Object.entries(user)) {
    if (v !== undefined && v !== null) {
      fields[k] = String(v)
    }
  }

  return webRequest<AuthResponse>('/auth/telegram', {
    method: 'POST',
    body: JSON.stringify(fields),
  })
}
