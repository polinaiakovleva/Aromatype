import type { Recommendation } from '../types/api'
import { BottleIcon } from '../web/components/icons'

interface PerfumeCardProps {
  recommendation: Recommendation
}

export default function PerfumeCard({ recommendation }: PerfumeCardProps) {
  const { perfume, reason } = recommendation
  const notes = [...perfume.notes_top, ...perfume.notes_middle, ...perfume.notes_base]

  function handleBuy(): void {
    const initData = window.Telegram?.WebApp?.initData ?? ''
    const base = `${window.location.origin}/perfume/${perfume.id}`
    const url = initData ? base + '?tg_init_data=' + encodeURIComponent(initData) : base
    window.location.href = url
  }

  return (
    <div className="perfume-card">
      <div className="perfume-card__image">
        {perfume.image_url
          ? <img src={perfume.image_url} alt={`${perfume.brand} ${perfume.name}`} />
          : <BottleIcon size={56} />
        }
      </div>

      <h3 className="perfume-name">{perfume.name}</h3>
      <p className="perfume-brand">{perfume.brand}</p>

      <div className="notes">
        {notes.map(note => (
          <span key={note} className="note">{note}</span>
        ))}
      </div>

      <p className="reason">{reason}</p>

      <button className="btn-buy" onClick={handleBuy}>
        Смотреть в магазине
      </button>
    </div>
  )
}
