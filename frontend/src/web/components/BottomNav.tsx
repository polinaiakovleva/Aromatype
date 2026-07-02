import { useNavigate, useLocation } from 'react-router-dom'
import { useCart } from '../context/CartContext'

const NAV_TABS = [
  {
    path: '/',
    label: 'Главная',
    icon: (
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M3 9l9-7 9 7v11a2 2 0 01-2 2H5a2 2 0 01-2-2z" />
        <polyline points="9 22 9 12 15 12 15 22" />
      </svg>
    ),
  },
  {
    path: '/catalog',
    label: 'Каталог',
    icon: (
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <rect x="3" y="3" width="7" height="7" rx="1" />
        <rect x="14" y="3" width="7" height="7" rx="1" />
        <rect x="3" y="14" width="7" height="7" rx="1" />
        <rect x="14" y="14" width="7" height="7" rx="1" />
      </svg>
    ),
  },
]

const PROFILE_TAB = {
  path: '/profile',
  label: 'Профиль',
  icon: (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2" />
      <circle cx="12" cy="7" r="4" />
    </svg>
  ),
}

const CART_ICON = (
  <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M6 2L3 6v14a2 2 0 002 2h14a2 2 0 002-2V6l-3-4z" />
    <line x1="3" y1="6" x2="21" y2="6" />
    <path d="M16 10a4 4 0 01-8 0" />
  </svg>
)

export function BottomNav() {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const { openCart, itemCount } = useCart()

  function isActive(path: string) {
    if (path === '/') return pathname === '/'
    return pathname.startsWith(path)
  }

  return (
    <nav className="bottom-nav" aria-label="Навигация">
      {NAV_TABS.map((tab) => (
        <button
          key={tab.path}
          className={`bottom-nav__tab${isActive(tab.path) ? ' bottom-nav__tab--active' : ''}`}
          onClick={() => navigate(tab.path)}
          aria-label={tab.label}
          aria-current={isActive(tab.path) ? 'page' : undefined}
        >
          {tab.icon}
          {tab.label}
        </button>
      ))}

      <button
        className="bottom-nav__tab bottom-nav__tab--cart"
        onClick={openCart}
        aria-label="Корзина"
      >
        <span style={{ position: 'relative', display: 'inline-flex' }}>
          {CART_ICON}
          {itemCount > 0 && (
            <span className="bottom-nav__badge">{itemCount > 9 ? '9+' : itemCount}</span>
          )}
        </span>
        Корзина
      </button>

      <button
        key={PROFILE_TAB.path}
        className={`bottom-nav__tab${isActive(PROFILE_TAB.path) ? ' bottom-nav__tab--active' : ''}`}
        onClick={() => navigate(PROFILE_TAB.path)}
        aria-label={PROFILE_TAB.label}
        aria-current={isActive(PROFILE_TAB.path) ? 'page' : undefined}
      >
        {PROFILE_TAB.icon}
        {PROFILE_TAB.label}
      </button>
    </nav>
  )
}
