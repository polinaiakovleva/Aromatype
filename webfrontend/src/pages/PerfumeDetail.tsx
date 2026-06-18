import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { getPerfume } from '../api/perfumes'
import { addFavorite, removeFavorite, getFavorites } from '../api/favorites'
import { NotesBubbles } from '../components/NotesBubbles'
import { Loader } from '../components/Loader'
import { useCart } from '../context/CartContext'
import { useAuth } from '../context/AuthContext'
import type { Perfume } from '../types/api'
import { BottleIcon } from '../components/icons'

export function PerfumeDetail() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { user } = useAuth()
  const { add, loading: cartLoading } = useCart()

  const [perfume, setPerfume] = useState<Perfume | null>(null)
  const [loading, setLoading] = useState(true)
  const [isFav, setIsFav] = useState(false)
  const [adding, setAdding] = useState(false)

  useEffect(() => {
    if (!id) return
    getPerfume(Number(id))
      .then(setPerfume)
      .catch(() => navigate('/catalog', { replace: true }))
      .finally(() => setLoading(false))
  }, [id, navigate])

  useEffect(() => {
    if (!user || !id) return
    getFavorites()
      .then((favs) => setIsFav(favs.some((f) => f.id === Number(id))))
      .catch(() => undefined)
  }, [user, id])

  async function handleFavToggle() {
    if (!user || !perfume) return
    const prev = isFav
    setIsFav(!prev)
    try {
      if (prev) await removeFavorite(perfume.id)
      else await addFavorite(perfume.id)
    } catch {
      setIsFav(prev)
    }
  }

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
      {/* Floating back / actions bar */}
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
            onClick={() => void handleFavToggle()}
            aria-label={isFav ? 'Убрать из избранного' : 'В избранное'}
            style={{ background: 'rgba(250,247,245,0.85)', backdropFilter: 'blur(8px)', borderRadius: 'var(--radius-pill)', color: isFav ? 'var(--accent)' : undefined }}
          >
            <svg width="20" height="20" fill={isFav ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="2">
              <path d="M20.84 4.61a5.5 5.5 0 00-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 00-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 000-7.78z" />
            </svg>
          </button>
        )}
      </div>

      <main className="page page--no-header">
        {/* Image */}
        <div className="detail-img-wrap">
          {perfume.image_url ? (
            <img src={perfume.image_url} alt={`${perfume.brand} ${perfume.name}`} className="detail-img" />
          ) : (
            <div className="detail-img-placeholder"><BottleIcon size={80} /></div>
          )}
        </div>

        <div className="detail-body">
          {/* Meta */}
          <div className="detail-meta">
            <div>
              <p className="detail-brand">{perfume.brand}</p>
              <h1 className="detail-name">{perfume.name}</h1>
            </div>
            <span className="detail-price">{perfume.price.toLocaleString('ru-RU')} ₽</span>
          </div>

          {/* Accords */}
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

          {/* Note pyramid */}
          <NotesBubbles
            top={perfume.notes_top}
            middle={perfume.notes_middle}
            base={perfume.notes_base}
          />

          {/* Description */}
          {perfume.description && (
            <div>
              <p className="notes-group__label">Описание</p>
              <p className="detail-description">{perfume.description}</p>
            </div>
          )}

          {/* Gender */}
          <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Пол: {perfume.gender}
          </p>
        </div>
      </main>

      {/* Sticky CTA */}
      <div className="detail-cta">
        {user ? (
          <button
            className="btn btn--primary btn--full"
            onClick={() => void handleAddToCart()}
            disabled={adding || cartLoading}
          >
            {adding ? 'Добавляем…' : 'В корзину'}
          </button>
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
