import { useNavigate } from 'react-router-dom'
import { useCart } from '../context/CartContext'

export function Header() {
  const navigate = useNavigate()
  const { itemCount, openCart } = useCart()

  return (
    <header className="header">
      <button
        className="header__icon-btn"
        onClick={() => navigate('/catalog')}
        aria-label="Каталог"
      >
        <svg width="22" height="22" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="11" cy="11" r="8" />
          <path d="M21 21l-4.35-4.35" />
        </svg>
      </button>

      <button
        className="header__logo"
        onClick={() => navigate('/')}
        style={{ background: 'none', border: 'none', cursor: 'pointer' }}
      >
        AromaType
      </button>

      <button
        className="header__icon-btn"
        onClick={openCart}
        aria-label="Корзина"
      >
        <svg width="22" height="22" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M6 2L3 6v14a2 2 0 002 2h14a2 2 0 002-2V6l-3-4z" />
          <line x1="3" y1="6" x2="21" y2="6" />
          <path d="M16 10a4 4 0 01-8 0" />
        </svg>
        {itemCount > 0 && (
          <span className="header__badge">{itemCount > 9 ? '9+' : itemCount}</span>
        )}
      </button>
    </header>
  )
}
