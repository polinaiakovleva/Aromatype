import { useNavigate } from 'react-router-dom'
import type { MouseEvent } from 'react'
import type { Perfume } from '../../types/api'
import { BottleIcon } from './icons'

interface Props {
  perfume: Perfume
  index?: number
  isFav?: boolean
  onFavToggle?: (id: number) => void
  /** Aroma type accent color (getAromaTypeColor(type).color) — renders the "подходит твоему аромотипу" marker when set. */
  aromaMatchColor?: string
}

export function PerfumeCard({ perfume, index = 0, isFav = false, onFavToggle, aromaMatchColor }: Props) {
  const navigate = useNavigate()
  const alt = index % 2 === 1

  function handleFav(e: MouseEvent) {
    e.stopPropagation()
    onFavToggle?.(perfume.id)
  }

  return (
    <div
      className={`perfume-card${alt ? ' perfume-card--alt' : ''}`}
      onClick={() => navigate(`/perfume/${perfume.id}`)}
      role="button"
      tabIndex={0}
      onKeyDown={(e) => e.key === 'Enter' && navigate(`/perfume/${perfume.id}`)}
    >
      <div className="perfume-card__img-wrap">
        {perfume.image_url ? (
          <img src={perfume.image_url} alt={`${perfume.brand} ${perfume.name}`} className="perfume-card__img" loading="lazy" />
        ) : (
          <div className="perfume-card__img-placeholder"><BottleIcon size={40} /></div>
        )}
        {aromaMatchColor && (
          <span
            className="perfume-card__match-badge"
            style={{ background: aromaMatchColor }}
            title="Подходит твоему аромотипу"
          >
            <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
              <path d="M12 2c0 0-7 8.5-7 13.5A7 7 0 0012 22a7 7 0 007-6.5C19 10.5 12 2 12 2z" />
            </svg>
          </span>
        )}
        {onFavToggle && (
          <button
            className={`perfume-card__fav${isFav ? ' perfume-card__fav--active' : ''}`}
            onClick={handleFav}
            aria-label={isFav ? 'Убрать из избранного' : 'В избранное'}
          >
            <svg width="16" height="16" fill={isFav ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="2">
              <path d="M13.87 2.4a3.57 3.57 0 00-5.05 0L8 3.22l-.82-.82a3.57 3.57 0 00-5.05 5.05l.82.82L8 13.11l5.05-5.05.82-.82a3.57 3.57 0 000-4.84z" />
            </svg>
          </button>
        )}
      </div>
      <div className="perfume-card__body">
        <span className="perfume-card__brand">{perfume.brand}</span>
        <span className="perfume-card__name">{perfume.name}</span>
        <span className="perfume-card__price">{perfume.price.toLocaleString('ru-RU')} ₽</span>
      </div>
    </div>
  )
}
