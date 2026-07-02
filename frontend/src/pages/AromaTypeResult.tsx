import { useNavigate, useLocation } from 'react-router-dom'
import type { AromaTypeResult } from '../types/api'
import PerfumeCard from '../components/PerfumeCard'

export const TYPE_LABELS: Record<string, string> = {
  amplifier:   'Усилитель',
  transformer: 'Трансформер',
  refiner:     'Утончённый',
  reactor:     'Реактивный',
}

export const FAMILY_LABELS: Record<string, string> = {
  floral:    'Цветочные',
  musky:     'Мускусные',
  aquatic:   'Водные',
  woody:     'Древесные',
  citrus:    'Цитрусовые',
  oriental:  'Восточные',
  green:     'Зелёные',
  gourmand:  'Гурманские',
}

// ── Reusable content block ──────────────────────────────────────────────────
// Used both on the full result page and inline in web Profile.

interface AromaTypeContentProps {
  result: AromaTypeResult
}

export function AromaTypeContent({ result }: AromaTypeContentProps) {
  const { type, explanation, families } = result
  const typeLabel = TYPE_LABELS[type] ?? type

  return (
    <>
      <p className="eyebrow">Твой аромотип</p>
      <h2 className="aroma-type-title">{typeLabel}</h2>
      <p className="profile">{explanation}</p>

      <p className="eyebrow eyebrow-spaced">Рекомендованные семейства</p>
      <div className="aroma-families">
        {families.map(f => (
          <span key={f} className="aroma-family-tag">
            {FAMILY_LABELS[f] ?? f}
          </span>
        ))}
      </div>
    </>
  )
}

// ── Full page ────────────────────────────────────────────────────────────────

interface ResultState {
  result: AromaTypeResult
}

function isResultState(s: unknown): s is ResultState {
  return typeof s === 'object' && s !== null && 'result' in s
}

export default function AromaTypeResultPage() {
  const navigate = useNavigate()
  const locationState = useLocation().state
  const state = isResultState(locationState) ? locationState : null

  if (!state?.result) {
    return (
      <div className="screen">
        <p>Нет данных. Пройди опрос сначала.</p>
        <button className="btn-fallback" onClick={() => navigate('/')}>На главную</button>
      </div>
    )
  }

  const { result } = state
  const recs = result.recommendations ?? []

  return (
    <div className="screen results">
      <AromaTypeContent result={result} />

      {recs.length > 0 && (
        <>
          <p className="eyebrow eyebrow-spaced">Подобранные ароматы</p>
          <div className="cards">
            {recs.map(item => (
              <PerfumeCard key={item.perfume.id} recommendation={item} />
            ))}
          </div>
        </>
      )}

      <button
        className="btn-buy"
        style={{ marginTop: 24 }}
        onClick={() => {
          const initData = window.Telegram?.WebApp?.initData ?? ''
          const base = 'https://aromatype.serveousercontent.com/'
          const url = initData
            ? base + '?tg_init_data=' + encodeURIComponent(initData)
            : base
          window.location.href = url
        }}
      >
        Перейти в магазин
      </button>

      <button className="btn-secondary" style={{ marginTop: 8 }} onClick={() => navigate('/aroma-type-survey')}>
        Пройти заново
      </button>
    </div>
  )
}
