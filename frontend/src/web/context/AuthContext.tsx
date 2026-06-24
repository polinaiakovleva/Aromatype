import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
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
