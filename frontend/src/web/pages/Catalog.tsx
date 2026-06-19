import { useEffect, useState, useMemo } from 'react'
import { listPerfumes } from '../../api/perfumes'
import { addFavorite, removeFavorite, getFavorites } from '../../api/favorites'
import { PerfumeCard } from '../components/PerfumeCard'
import { Loader } from '../components/Loader'
import { SearchEmptyIcon } from '../components/icons'
import { useAuth } from '../context/AuthContext'
import type { Perfume } from '../../types/api'

const GENDER_FILTERS = [
  { label: 'Все',    value: '' },
  { label: 'Женские', value: 'женский' },
  { label: 'Мужские', value: 'мужской' },
  { label: 'Унисекс', value: 'унисекс' },
]

export function Catalog() {
  const { user } = useAuth()
  const [perfumes, setPerfumes] = useState<Perfume[]>([])
  const [favIds, setFavIds] = useState<Set<number>>(new Set())
  const [loading, setLoading] = useState(true)
  const [search, setSearch] = useState('')
  const [gender, setGender] = useState('')

  useEffect(() => {
    listPerfumes()
      .then(setPerfumes)
      .catch(() => setPerfumes([]))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    if (!user) return
    getFavorites()
      .then((favs) => setFavIds(new Set(favs.map((f) => f.id))))
      .catch(() => undefined)
  }, [user])

  const filtered = useMemo(() => {
    let list = perfumes
    if (gender) list = list.filter((p) => p.gender === gender)
    if (search.trim()) {
      const q = search.trim().toLowerCase()
      list = list.filter(
        (p) =>
          p.name.toLowerCase().includes(q) ||
          p.brand.toLowerCase().includes(q) ||
          p.accords.some((a) => a.toLowerCase().includes(q)),
      )
    }
    return list
  }, [perfumes, gender, search])

  async function handleFavToggle(id: number) {
    if (!user) return
    const isFav = favIds.has(id)
    setFavIds((prev) => {
      const next = new Set(prev)
      isFav ? next.delete(id) : next.add(id)
      return next
    })
    try {
      if (isFav) await removeFavorite(id)
      else await addFavorite(id)
    } catch {
      setFavIds((prev) => {
        const next = new Set(prev)
        isFav ? next.add(id) : next.delete(id)
        return next
      })
    }
  }

  return (
    <main className="page">
      <div className="search-bar" style={{ marginTop: 12 }}>
        <svg className="search-bar__icon" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="11" cy="11" r="8" />
          <path d="M21 21l-4.35-4.35" />
        </svg>
        <input
          className="search-bar__input"
          type="text"
          placeholder="Поиск по названию или ноте…"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
        {search && (
          <button className="search-bar__clear" onClick={() => setSearch('')} aria-label="Очистить">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <line x1="18" y1="6" x2="6" y2="18" />
              <line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>
        )}
      </div>

      <div className="filter-tabs">
        {GENDER_FILTERS.map((f) => (
          <button
            key={f.value}
            className={`filter-tab${gender === f.value ? ' filter-tab--active' : ''}`}
            onClick={() => setGender(f.value)}
          >
            {f.label}
          </button>
        ))}
      </div>

      {loading ? (
        <Loader text="Загружаем каталог…" />
      ) : filtered.length === 0 ? (
        <div className="empty-state">
          <span className="empty-state__icon"><SearchEmptyIcon /></span>
          <p className="empty-state__title">Ничего не найдено</p>
          <p className="empty-state__sub">Попробуй другой запрос или сбрось фильтры</p>
        </div>
      ) : (
        <div className="catalog-grid">
          {filtered.map((p, i) => (
            <PerfumeCard
              key={p.id}
              perfume={p}
              index={i}
              isFav={favIds.has(p.id)}
              onFavToggle={user ? handleFavToggle : undefined}
            />
          ))}
        </div>
      )}
    </main>
  )
}
