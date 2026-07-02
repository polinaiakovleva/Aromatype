import { useNavigate } from 'react-router-dom'
import { PerfumeCard } from '../components/PerfumeCard'
import { Loader } from '../components/Loader'
import { LockIcon, HeartOutlineIcon } from '../components/icons'
import { useAuth } from '../context/AuthContext'
import { useFavorites } from '../context/FavoritesContext'

export function Favorites() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const { favItems, loading, toggle } = useFavorites()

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
      <button className="header__icon-btn page-back-btn" onClick={() => navigate(-1)} aria-label="Назад">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="15 18 9 12 15 6" />
        </svg>
      </button>
      <h1 className="section-title" style={{ marginBottom: 20 }}>Избранное</h1>

      {favItems.length === 0 ? (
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
          {favItems.map((p, i) => (
            <PerfumeCard
              key={p.id}
              perfume={p}
              index={i}
              isFav={true}
              onFavToggle={toggle}
            />
          ))}
        </div>
      )}
    </main>
  )
}
