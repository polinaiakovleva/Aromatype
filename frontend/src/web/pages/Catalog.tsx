import { useEffect, useLayoutEffect, useState, useMemo, useRef, useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import { listPerfumesPaged } from '../../api/perfumes'
import { PerfumeCard } from '../components/PerfumeCard'
import { Loader } from '../components/Loader'
import { SearchEmptyIcon } from '../components/icons'
import { useAuth } from '../context/AuthContext'
import { useFavorites } from '../context/FavoritesContext'
import { useAromaType } from '../context/AromaTypeContext'
import { useCatalogCache } from '../context/CatalogCacheContext'
import { getAromaTypeColor } from '../../pages/AromaTypeResult'
import type { Perfume } from '../../types/api'

const PAGE_SIZE = 40

const GENDER_FILTERS = [
  { label: 'Все',     value: '' },
  { label: 'Женские', value: 'женский' },
  { label: 'Мужские', value: 'мужской' },
  { label: 'Унисекс', value: 'унисекс' },
]

export function Catalog() {
  const { user } = useAuth()
  const { favIds, toggle: toggleFav } = useFavorites()
  const { aromaType } = useAromaType()
  // Ref object living above <Routes> in web/App.tsx — survives the full
  // unmount/remount React Router does every time we navigate to a product
  // page and back, so returning to the catalog doesn't mean re-fetching from
  // offset 0 or losing scroll position. See CatalogCacheContext.tsx.
  const cache = useCatalogCache()
  const [searchParams, setSearchParams] = useSearchParams()
  const [perfumes, setPerfumes] = useState<Perfume[]>(() => cache.current.perfumes)
  const [total, setTotal] = useState(() => cache.current.total)
  const [loading, setLoading] = useState(() => !cache.current.loaded)
  const [loadingMore, setLoadingMore] = useState(false)
  const [loadError, setLoadError] = useState(false)
  const [loadMoreError, setLoadMoreError] = useState(false)
  const mainRef = useRef<HTMLElement>(null)
  const sentinelRef = useRef<HTMLDivElement>(null)

  const search = searchParams.get('q') ?? ''
  const gender = searchParams.get('gender') ?? ''

  function setSearch(value: string) {
    setSearchParams((prev) => {
      const next = new URLSearchParams(prev)
      value ? next.set('q', value) : next.delete('q')
      return next
    }, { replace: true })
  }

  function setGender(value: string) {
    setSearchParams((prev) => {
      const next = new URLSearchParams(prev)
      value ? next.set('gender', value) : next.delete('gender')
      return next
    }, { replace: true })
  }

  const loadPage = useCallback((offset: number, append: boolean, limit = PAGE_SIZE) => {
    if (offset === 0) { setLoading(true); setLoadError(false) }
    else { setLoadingMore(true); setLoadMoreError(false) }

    listPerfumesPaged(limit, offset)
      .then(({ items, total }) => {
        if (import.meta.env.DEV) {
          console.log(`[catalog] fetched ${items.length} item(s) at offset=${offset} (limit=${limit}, total=${total})`)
        }
        setPerfumes((prev) => {
          const next = append ? [...prev, ...items] : items
          cache.current.perfumes = next
          return next
        })
        setTotal(total)
        cache.current.total = total
        cache.current.loaded = true
      })
      .catch(() => {
        if (append) setLoadMoreError(true)
        else { setPerfumes([]); setLoadError(true) }
      })
      .finally(() => {
        setLoading(false)
        setLoadingMore(false)
      })
  }, [cache])

  // Only fetch the first page if we don't already have a cached catalog —
  // this is what makes returning from a product page instant instead of
  // showing a full-catalog loading spinner again.
  useEffect(() => {
    if (!cache.current.loaded) loadPage(0, false, PAGE_SIZE)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // Restore scroll position exactly once, on mount, if we're rendering from
  // cache (items already present so the grid has real height to scroll into).
  // useLayoutEffect avoids a visible jump-then-snap by applying it before paint.
  useLayoutEffect(() => {
    if (cache.current.loaded && mainRef.current) {
      mainRef.current.scrollTop = cache.current.scrollTop
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    const el = mainRef.current
    if (!el) return
    function saveScroll() {
      cache.current.scrollTop = el!.scrollTop
    }
    el.addEventListener('scroll', saveScroll, { passive: true })
    return () => el.removeEventListener('scroll', saveScroll)
  }, [cache])

  const aromaMatch = useMemo(() => {
    if (!aromaType?.has_result || !aromaType.type) return null
    return { ids: new Set(aromaType.matchingPerfumeIds ?? []), color: getAromaTypeColor(aromaType.type).color }
  }, [aromaType])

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

  const hasMore = perfumes.length < total

  useEffect(() => {
    const sentinel = sentinelRef.current
    if (!sentinel || !hasMore || loading || loadMoreError) return

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting && !loadingMore) {
          loadPage(perfumes.length, true)
        }
      },
      { root: mainRef.current, rootMargin: '300px' },
    )
    observer.observe(sentinel)
    return () => observer.disconnect()
  }, [hasMore, loading, loadingMore, loadMoreError, perfumes.length, loadPage])

  return (
    <main className="page" ref={mainRef}>
      <div className="search-bar" style={{ marginTop: 12 }}>
        <svg className="search-bar__icon" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="11" cy="11" r="8" />
          <path d="M21 21l-4.35-4.35" />
        </svg>
        <input
          className="search-bar__input"
          type="text"
          placeholder="Поиск по названию или бренду…"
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
      ) : loadError ? (
        <div className="empty-state">
          <span className="empty-state__icon"><SearchEmptyIcon /></span>
          <p className="empty-state__title">Не удалось загрузить каталог</p>
          <p className="empty-state__sub">Проверь соединение и попробуй ещё раз</p>
          <button className="btn btn--outline" style={{ marginTop: 12 }} onClick={() => loadPage(0, false)}>
            Повторить
          </button>
        </div>
      ) : filtered.length === 0 ? (
        <div className="empty-state">
          <span className="empty-state__icon"><SearchEmptyIcon /></span>
          <p className="empty-state__title">Ничего не найдено</p>
          <p className="empty-state__sub">Попробуй другой запрос или сбрось фильтры</p>
        </div>
      ) : (
        <>
          <div className="catalog-grid">
            {filtered.map((p, i) => (
              <PerfumeCard
                key={p.id}
                perfume={p}
                index={i}
                isFav={favIds.has(p.id)}
                onFavToggle={user ? toggleFav : undefined}
                aromaMatchColor={aromaMatch?.ids.has(p.id) ? aromaMatch.color : undefined}
              />
            ))}
          </div>

          {hasMore && (
            <div ref={sentinelRef} style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', gap: 8, marginTop: 24, marginBottom: 8, minHeight: 40 }}>
              {loadingMore ? (
                <Loader text="Загружаем ещё…" />
              ) : loadMoreError ? (
                <>
                  <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>Не удалось загрузить ещё товары</p>
                  <button className="btn btn--outline" onClick={() => loadPage(perfumes.length, true)}>
                    Повторить
                  </button>
                </>
              ) : null}
            </div>
          )}
        </>
      )}
    </main>
  )
}
