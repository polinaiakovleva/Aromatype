import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { getPerfume } from '../../api/perfumes'
import { NotesBubbles } from '../components/NotesBubbles'
import { Loader } from '../components/Loader'
import { useCart } from '../context/CartContext'
import { useAuth } from '../context/AuthContext'
import { useFavorites } from '../context/FavoritesContext'
import type { Perfume } from '../../types/api'
import { BottleIcon } from '../components/icons'

export function PerfumeDetail() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { user } = useAuth()
  const { add, increment, decrement, remove, items: cartItems, loading: cartLoading } = useCart()
  const { favIds, toggle: toggleFav } = useFavorites()

  const [perfume, setPerfume] = useState<Perfume | null>(null)
  const [loading, setLoading] = useState(true)
  const [adding, setAdding] = useState(false)

  const isFav = perfume != null && favIds.has(perfume.id)
  const cartQty = perfume != null ? cartItems.find((i) => i.perfume.id === perfume.id)?.quantity ?? 0 : 0

  useEffect(() => {
    if (!id) return
    getPerfume(Number(id))
      .then(setPerfume)
      .catch(() => navigate('/catalog', { replace: true }))
      .finally(() => setLoading(false))
  }, [id, navigate])

  async function handleAddToCart() {
    if (!perfume) return
    setAdding(true)
    try {
      await add(perfume.id)
    } finally {
      setAdding(false)
    }
  }

  if (loading) {
    return (
      <main className="page">
        <Loader text="Загружаем аромат…" />
      </main>
    )
  }

  if (!perfume) return null

  return (
    <>
      <div className="detail-header">
        <button
          className="header__icon-btn"
          onClick={() => navigate(-1)}
          aria-label="Назад"
          style={{ background: 'rgba(250,247,245,0.85)', backdropFilter: 'blur(8px)', borderRadius: 'var(--radius-pill)' }}
        >
          <svg width="20" height="20" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="15 18 9 12 15 6" />
          </svg>
        </button>

        {user && (
          <button
            className="header__icon-btn"
            onClick={() => perfume && void toggleFav(perfume.id)}
            aria-label={isFav ? 'Убрать из избранного' : 'В избранное'}
            style={{ background: 'rgba(250,247,245,0.85)', backdropFilter: 'blur(8px)', borderRadius: 'var(--radius-pill)', color: isFav ? 'var(--accent)' : undefined }}
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill={isFav ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="2">
              <path d="M20.84 4.61a5.5 5.5 0 00-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 00-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 000-7.78z" />
            </svg>
          </button>
        )}
      </div>

      <main className="page page--no-header">
        <div className="detail-img-wrap">
          {perfume.image_url ? (
            <img src={perfume.image_url} alt={`${perfume.brand} ${perfume.name}`} className="detail-img" />
          ) : (
            <div className="detail-img-placeholder"><BottleIcon size={80} /></div>
          )}
        </div>

        <div className="detail-body">
          <div className="detail-meta">
            <div>
              <p className="detail-brand">{perfume.brand}</p>
              <h1 className="detail-name">{perfume.name}</h1>
            </div>
            <span className="detail-price">{perfume.price.toLocaleString('ru-RU')} ₽</span>
          </div>

          {perfume.accords.length > 0 && (
            <div>
              <p className="notes-group__label">Аккорды</p>
              <div className="detail-accords">
                {perfume.accords.map((a) => (
                  <span key={a} className="accord-tag">{a}</span>
                ))}
              </div>
            </div>
          )}

          <NotesBubbles
            top={perfume.notes_top}
            middle={perfume.notes_middle}
            base={perfume.notes_base}
          />

          {perfume.description && (
            <div>
              <p className="notes-group__label">Описание</p>
              <p className="detail-description">{perfume.description}</p>
            </div>
          )}

          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Пол: {perfume.gender}
          </p>
        </div>
      </main>

      <div className="detail-cta">
        {user ? (
          cartQty > 0 ? (
            <div className="cart-item__qty cart-item__qty--full">
              <button
                className="cart-item__qty-btn"
                onClick={() => { if (cartQty <= 1) void remove(perfume.id); else void decrement(perfume.id) }}
                aria-label="Уменьшить"
              >
                {cartQty <= 1 ? '✕' : '−'}
              </button>
              <span className="cart-item__qty-num">{cartQty}</span>
              <button className="cart-item__qty-btn" onClick={() => void increment(perfume.id)} aria-label="Увеличить">+</button>
            </div>
          ) : (
            <button
              className="btn btn--primary btn--full"
              onClick={() => void handleAddToCart()}
              disabled={adding || cartLoading}
            >
              {adding ? 'Добавляем…' : 'В корзину'}
            </button>
          )
        ) : (
          <button
            className="btn btn--outline btn--full"
            onClick={() => navigate('/profile')}
          >
            Войдите, чтобы добавить в корзину
          </button>
        )}
      </div>
    </>
  )
}
