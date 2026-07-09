import { useState, useEffect } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import type { AromaTypeResult } from '../types/api'
import PerfumeCard from '../components/PerfumeCard'
import { getAromaType, getWebAromaType } from '../api/aromaType'
import { isTMAMode } from '../constants/appMode'

export const TYPE_LABELS: Record<string, string> = {
  amplifier:   'Усилитель',
  transformer: 'Трансформер',
  refiner:     'Утончённый',
  reactor:     'Реактивный',
}

// Maps each aroma type to its CSS custom properties (see :root in styles.css /
// web/styles.css). Single source of truth so the color logic isn't duplicated
// between the web profile card and the survey result page.
export const AROMA_TYPE_COLORS: Record<string, { color: string; tint: string }> = {
  amplifier:   { color: 'var(--aroma-amplifier)',   tint: 'var(--aroma-amplifier-tint)' },
  transformer: { color: 'var(--aroma-transformer)', tint: 'var(--aroma-transformer-tint)' },
  refiner:     { color: 'var(--aroma-refiner)',     tint: 'var(--aroma-refiner-tint)' },
  reactor:     { color: 'var(--aroma-reactor)',     tint: 'var(--aroma-reactor-tint)' },
}

export function getAromaTypeColor(type: string): { color: string; tint: string } {
  return AROMA_TYPE_COLORS[type] ?? { color: 'var(--accent)', tint: 'var(--surface-2)' }
}

export const FAMILY_LABELS: Record<string, string> = {
  floral:    'Цветочные',
  musky:     'Мускусные',
  aquatic:   'Водные',
  woody:     'Древесные',
  citrus:    'Цитрусовые',
  oriental:  'Восточные',
  leather:   'Кожаные',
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
  const typeColor = getAromaTypeColor(type)

  return (
    <>
      <p className="eyebrow">Твой аромотип</p>
      <h2 className="aroma-type-title" style={{ color: typeColor.color }}>{typeLabel}</h2>
      <p className="profile" style={{ borderLeft: `4px solid ${typeColor.color}`, background: typeColor.tint }}>
        {explanation}
      </p>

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

  // navigate(..., { state }) is held purely in memory by React Router — it
  // never survives a reload (not localStorage, not the URL, nothing).
  // Telegram's WebView has repeatedly been observed reloading mid-navigation
  // (see the mock-payment mode-marker bug), which would otherwise land here
  // with no result and nothing to show. The backend already persists the
  // classified result (SaveAromaType/GetAromaType), so fall back to fetching
  // it from there instead of just giving up.
  const [fetched, setFetched] = useState<AromaTypeResult | null>(null)
  const [fetchDone, setFetchDone] = useState(false)

  useEffect(() => {
    // Belt and suspenders: this effect only runs once (empty deps below), so
    // if state.result is present at mount it must mark the fetch "done" too —
    // otherwise, if state were ever lost on a later re-render without a fresh
    // mount (this exact class of bug is what useStickyShopModeMarker's
    // state-forwarding fix in web/App.tsx addresses), fetchDone would stay
    // false forever and this page would show a permanent spinner instead of
    // degrading to the "no data" screen.
    if (state?.result) {
      setFetchDone(true)
      return
    }
    // window.Telegram.WebApp.initData is truthy for the whole Mini App
    // session regardless of which tree is mounted (see App.tsx's
    // resolveMode()) — it does NOT tell you which auth scheme this session
    // is actually using. Use the same already-resolved signal resolveMode()
    // does instead, or a shop-mode user would hit the TMA-only endpoint and
    // wait out a very long client timeout instead of getting a fast answer.
    const fetchResult = isTMAMode() ? getAromaType : getWebAromaType

    let cancelled = false
    fetchResult()
      .then((res) => {
        if (cancelled) return
        if (res.has_result && res.type && res.explanation) {
          setFetched({
            type: res.type,
            explanation: res.explanation,
            families: res.families ?? [],
            recommendations: res.recommendations ?? [],
          })
        }
      })
      .finally(() => {
        if (!cancelled) setFetchDone(true)
      })
    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const result = state?.result ?? fetched

  if (!result) {
    if (!fetchDone) {
      return (
        <div className="screen" style={{ alignItems: 'center', justifyContent: 'center' }}>
          <div className="loader-spinner" />
        </div>
      )
    }
    return (
      <div className="screen">
        <p>Нет данных. Пройди опрос сначала.</p>
        <button className="btn-fallback" onClick={() => navigate('/')}>На главную</button>
      </div>
    )
  }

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
