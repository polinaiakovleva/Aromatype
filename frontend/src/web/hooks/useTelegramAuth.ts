import { useEffect } from 'react'
import { useAuth } from '../context/AuthContext'
import { telegramLogin } from '../../api/auth'
import type { TelegramUser } from '../../types/api'

/**
 * Registers the global onTelegramAuth callback for the Telegram Login Widget.
 * When triggered, verifies data on the backend and stores the JWT token.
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
        console.error('Telegram auth error:', err)
      }
    }
    return () => {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      delete (window as any).onTelegramAuth
    }
  }, [login])
}
