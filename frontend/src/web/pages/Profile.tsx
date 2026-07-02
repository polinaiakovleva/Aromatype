import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { telegramLogin } from '../../api/auth'
import { getWebAromaType } from '../../api/aromaType'
import { FlowerLogoIcon } from '../components/icons'
import { TYPE_LABELS } from '../../pages/AromaTypeResult'
import type { TelegramUser, AromaTypeResponse } from '../../types/api'

const BOT_NAME: string = (import.meta.env.VITE_TG_BOT_NAME as string | undefined) ?? 'AromaTypeBot'

export function Profile() {
  const navigate = useNavigate()
  const { user, login, logout } = useAuth()
  const loginRef = useRef<HTMLDivElement>(null)
  const [authError, setAuthError] = useState<string | null>(null)
  const [authLoading, setAuthLoading] = useState(false)
  const [aromaType, setAromaType] = useState<AromaTypeResponse | null>(null)

  // Handle redirect-based auth: Telegram appends params to the URL after auth
  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const hash = params.get('hash')
    if (!hash || user) return

    const fields: Record<string, string> = {}
    params.forEach((v, k) => { fields[k] = v })

    setAuthLoading(true)
    telegramLogin(fields as unknown as TelegramUser)
      .then(({ token, telegram_id }) => {
        const tgUser: TelegramUser = {
          id: telegram_id,
          first_name: params.get('first_name') ?? '',
          last_name: params.get('last_name') ?? undefined,
          username: params.get('username') ?? undefined,
          photo_url: params.get('photo_url') ?? undefined,
          auth_date: Number(params.get('auth_date')),
          hash,
        }
        login(tgUser, token)
        // Clean URL so refresh doesn't re-process the params
        window.history.replaceState({}, '', '/profile')
      })
      .catch((err) => {
        setAuthError(err instanceof Error ? err.message : 'Ошибка авторизации')
        window.history.replaceState({}, '', '/profile')
      })
      .finally(() => setAuthLoading(false))
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])  // run once on mount only

  useEffect(() => {
    const container = loginRef.current
    if (!container || user) return

    const script = document.createElement('script')
    script.src = 'https://telegram.org/js/telegram-widget.js?22'
    script.setAttribute('data-telegram-login', BOT_NAME)
    script.setAttribute('data-size', 'large')
    // data-auth-url = full-page redirect after auth (no popup/window.opener needed)
    script.setAttribute('data-auth-url', `${window.location.origin}/profile`)
    script.setAttribute('data-request-access', 'write')
    script.setAttribute('data-radius', '12')
    script.async = true
    container.appendChild(script)

    return () => {
      if (container.contains(script)) container.removeChild(script)
    }
  }, [user])

  // Fetch aroma type when user is logged in
  useEffect(() => {
    if (!user) return
    getWebAromaType().then(setAromaType).catch(() => {})
  }, [user])

  if (!user) {
    return (
      <main className="page">
        <div className="login-page" style={{ minHeight: 'calc(100vh - 120px)' }}>
          <div className="login-logo"><FlowerLogoIcon size={64} /></div>
          <h1 className="login-title">Войдите в AromaType</h1>
          <p className="login-sub">
            Авторизация через Telegram — быстро и без паролей
          </p>
          {authLoading ? (
            <p style={{ fontSize: 14, color: 'var(--text-muted)', marginTop: 16 }}>Входим…</p>
          ) : (
            <div ref={loginRef} />
          )}

          {authError && (
            <div style={{ marginTop: 16, textAlign: 'center' }}>
              <p style={{ color: 'var(--accent)', fontSize: 14, marginBottom: 12 }}>
                {authError}
              </p>
              <button
                className="btn btn--outline"
                onClick={() => window.location.reload()}
              >
                Попробовать ещё раз
              </button>
            </div>
          )}
        </div>
      </main>
    )
  }

  const displayName = [user.first_name, user.last_name].filter(Boolean).join(' ')

  return (
    <main className="page">
      <div className="profile-header">
        {user.photo_url ? (
          <img src={user.photo_url} alt={displayName} className="profile-avatar" referrerPolicy="no-referrer" />
        ) : (
          <div className="profile-avatar-placeholder">
            {user.first_name[0]?.toUpperCase() ?? '?'}
          </div>
        )}
        <div>
          <p className="profile-name">{displayName}</p>
          {user.username && (
            <p className="profile-username">@{user.username}</p>
          )}
        </div>
      </div>

      {/* ── Аромотип секция ─────────────────────────────────── */}
      <div className="profile-aroma-section">
        <p className="profile-section-title">Аромотип</p>
        {aromaType === null && (
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>Загрузка…</p>
        )}
        {aromaType !== null && !aromaType.has_result && (
          <button
            className="profile-menu-item"
            onClick={() => navigate('/aroma-type-survey')}
          >
            <span className="profile-menu-item__icon">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="16"/><line x1="8" y1="12" x2="16" y2="12"/>
              </svg>
            </span>
            <span className="profile-menu-item__label">Узнать свой аромотип</span>
            <svg className="profile-menu-item__arrow" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="9 18 15 12 9 6" /></svg>
          </button>
        )}
        {aromaType !== null && aromaType.has_result && aromaType.type && (
          <>
            <p className="profile-aroma-type-label">
              Твой аромотип: <strong>{TYPE_LABELS[aromaType.type] ?? aromaType.type}</strong>
            </p>
            <button
              className="profile-menu-item"
              onClick={() =>
                navigate('/aroma-type-result', {
                  state: {
                    result: {
                      type: aromaType.type,
                      explanation: aromaType.explanation ?? '',
                      families: aromaType.families ?? [],
                      recommendations: aromaType.recommendations ?? [],
                    },
                  },
                })
              }
            >
              <span className="profile-menu-item__icon">
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/>
                </svg>
              </span>
              <span className="profile-menu-item__label">Подробнее</span>
              <svg className="profile-menu-item__arrow" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="9 18 15 12 9 6" /></svg>
            </button>
            <button
              className="profile-menu-item"
              onClick={() => navigate('/aroma-type-survey')}
            >
              <span className="profile-menu-item__icon">
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <polyline points="23 4 23 10 17 10"/><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/>
                </svg>
              </span>
              <span className="profile-menu-item__label">Пройти заново</span>
              <svg className="profile-menu-item__arrow" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="9 18 15 12 9 6" /></svg>
            </button>
          </>
        )}
      </div>

      <nav className="profile-menu">
        <button className="profile-menu-item" onClick={() => navigate('/favorites')}>
          <span className="profile-menu-item__icon">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M20.84 4.61a5.5 5.5 0 00-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 00-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 000-7.78z" />
            </svg>
          </span>
          <span className="profile-menu-item__label">Избранное</span>
          <svg className="profile-menu-item__arrow" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="9 18 15 12 9 6" /></svg>
        </button>

        <button className="profile-menu-item" onClick={() => navigate('/orders')}>
          <span className="profile-menu-item__icon">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" /><polyline points="14 2 14 8 20 8" /><line x1="16" y1="13" x2="8" y2="13" /><line x1="16" y1="17" x2="8" y2="17" /><polyline points="10 9 9 9 8 9" />
            </svg>
          </span>
          <span className="profile-menu-item__label">Мои заказы</span>
          <svg className="profile-menu-item__arrow" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polyline points="9 18 15 12 9 6" /></svg>
        </button>

        <button
          className="profile-menu-item"
          onClick={logout}
          style={{ color: 'var(--accent)' }}
        >
          <span className="profile-menu-item__icon" style={{ color: 'var(--accent)' }}>
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4" /><polyline points="16 17 21 12 16 7" /><line x1="21" y1="12" x2="9" y2="12" />
            </svg>
          </span>
          <span className="profile-menu-item__label">Выйти</span>
        </button>
      </nav>
    </main>
  )
}
