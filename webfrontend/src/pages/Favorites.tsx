import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { getFavorites, removeFavorite } from '../api/favorites'
import { PerfumeCard } from '../components/PerfumeCard'
import { Loader } from '../components/Loader'
import { LockIcon, HeartOutlineIcon } from '../components/icons'
import { useAuth } from '../context/AuthContext'
import type { Perfume } from '../types/api'

export function Favorites() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const [items, setItems] = useState<Perfume[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!user) { setLoading(false); return }
    getFavorites()
      .then(setItems)
      .catch(() => setItems([]))
      .finally(() => setLoading(false))
  }, [user])

  async function handleRemove(id: number) {
    setItems((prev) => prev.filter((p) => p.id !== id))
    try {
      await removeFavorite(id)
    } catch {
      // revert silently on error — re-fetch to restore
      getFavorites().then(setItems).catch(() => undefined)
    }
  }

  if (!user) {
    return (
      <main className="page">
        <div className="empty-state">
          <span className="empty-state__icon"><LockIcon /></span>
          <p className="empty-state__title">Войдите в аккаунт</p>
          <p className="empty-state__sub">Чтобы сохранять избранные ароматы, нужно авторизоваться</p>
          <button
            className="btn btn--primary"
            style={{ marginTop: 8 }}
            onClick={() => navigate('/profile')}
          >
            Войти через Telegram
          </button>
        </div>
      </main>
    )
  }

  if (loading) {
    return (
      <main className="page">
        <Loader text="Загружаем избранное…" />
      </main>
    )
  }

  return (
    <main className="page">
      <h1 className="section-title" style={{ marginBottom: 20 }}>Избранное</h1>

      {items.length === 0 ? (
        <div className="empty-state">
          <span className="empty-state__icon"><HeartOutlineIcon /></span>
          <p className="empty-state__title">Пусто</p>
          <p className="empty-state__sub">Добавляй понравившиеся ароматы, нажимая на сердечко</p>
          <button
            className="btn btn--outline"
            style={{ marginTop: 8 }}
            onClick={() => navigate('/catalog')}
          >
            Перейти в каталог
          </button>
        </div>
      ) : (
        <div className="catalog-grid">
          {items.map((p, i) => (
            <PerfumeCard
              key={p.id}
              perfume={p}
              index={i}
              isFav={true}
              onFavToggle={handleRemove}
            />
          ))}
        </div>
      )}
    </main>
  )
}
