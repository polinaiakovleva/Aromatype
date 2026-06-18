import { useEffect } from 'react'
import { useAuth } from '../context/AuthContext'
import { telegramLogin } from '../api/auth'
import type { TelegramUser } from '../types/api'

/**
 * Регистрирует глобальный коллбэк onTelegramAuth для Telegram Login Widget.
 * При срабатывании — верифицирует данные на бэке и сохраняет JWT токен.
 */
export function useTelegramAuth() {
  const { login } = useAuth()

  useEffect(() => {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    ;(window as any).onTelegramAuth = async (user: TelegramUser) => {
      try {
        const { token } = await telegramLogin(user)
        login(user, token)
      } catch (err) {
        console.error('Ошибка авторизации через Telegram:', err)
      }
    }
    return () => {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      delete (window as any).onTelegramAuth
    }
  }, [login])
}
