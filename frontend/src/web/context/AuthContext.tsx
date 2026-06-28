import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
import { tmaLogin } from '../../api/auth'
import type { TelegramUser } from '../../types/api'

interface AuthContextValue {
  user: TelegramUser | null
  token: string | null
  login: (user: TelegramUser, token: string) => void
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

function readStoredUser(): TelegramUser | null {
  try {
    const raw = localStorage.getItem('tg_user')
    return raw ? (JSON.parse(raw) as TelegramUser) : null
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<TelegramUser | null>(readStoredUser)
  const [token, setToken] = useState<string | null>(() => localStorage.getItem('jwt_token'))

  const login = useCallback((u: TelegramUser, jwt: string) => {
    localStorage.setItem('tg_user', JSON.stringify(u))
    localStorage.setItem('jwt_token', jwt)
    setUser(u)
    setToken(jwt)
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem('tg_user')
    localStorage.removeItem('jwt_token')
    setUser(null)
    setToken(null)
  }, [])

  // Seamless auth from TMA: if URL contains ?tg_init_data=, exchange it for a JWT
  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const initData = params.get('tg_init_data')
    if (!initData || user) return

    tmaLogin(initData)
      .then((res) => {
        const tgUser: TelegramUser = {
          id: res.telegram_id,
          first_name: res.first_name,
          last_name: res.last_name,
          username: res.username,
          photo_url: res.photo_url,
          auth_date: Math.floor(Date.now() / 1000),
          hash: '',
        }
        login(tgUser, res.token)
        // Remove initData from URL — it's a one-time token
        params.delete('tg_init_data')
        const clean = params.toString()
        window.history.replaceState({}, '', clean ? '?' + clean : window.location.pathname)
      })
      .catch(() => {
        // Silent fail — user will see login button on profile page
      })
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    window.addEventListener('auth:logout', logout)
    return () => window.removeEventListener('auth:logout', logout)
  }, [logout])

  return (
    <AuthContext.Provider value={{ user, token, login, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider')
  return ctx
}
