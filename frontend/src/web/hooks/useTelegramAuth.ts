import { useEffect } from 'react'
import { useAuth } from '../context/AuthContext'
import { telegramLogin } from '../../api/auth'
import type { TelegramUser } from '../../types/api'

/**
 * Registers the global onTelegramAuth callback for the Telegram Login Widget.
 * Calls onError(message) when auth fails so the UI can show feedback.
 * After failure the widget won't re-open; caller must reload the page to retry.
 */
export function useTelegramAuth(onError?: (msg: string) => void) {
  const { login } = useAuth()

  useEffect(() => {
    ;(window as any).onTelegramAuth = async (user: TelegramUser) => {
      try {
        const { token } = await telegramLogin(user)
        login(user, token)
      } catch (err) {
        console.error('Telegram auth error:', err)
        const msg = err instanceof Error ? err.message : 'Ошибка авторизации'
        onError?.(msg)
      }
    }
    return () => {
      delete (window as any).onTelegramAuth
    }
  }, [login, onError])
}
