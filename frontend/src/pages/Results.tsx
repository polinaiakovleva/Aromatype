import { useCallback } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import { useMainButton } from '../hooks/useTelegram'
import type { SurveyResponse } from '../types/api'
import PerfumeCard from '../components/PerfumeCard'

interface ResultsState {
  data: SurveyResponse
}

function isResultsState(s: unknown): s is ResultsState {
  return typeof s === 'object' && s !== null && 'data' in s
}

export default function Results() {
  const navigate = useNavigate()
  const locationState = useLocation().state
  const state         = isResultsState(locationState) ? locationState : null

  const handleRestart = useCallback(() => navigate('/'), [navigate])

  useMainButton({
    text: 'Пройти заново',
    onClick: handleRestart,
    show: Boolean(state?.data),
  })

  if (!state?.data) {
    return (
      <div className="screen">
        <p>Нет данных. Пройди опрос сначала.</p>
        <button className="btn-fallback" onClick={() => navigate('/')}>
          На главную
        </button>
      </div>
    )
  }

  const { profile, recommendations } = state.data

  return (
    <div className="screen results">
      <p className="eyebrow">Твой профиль</p>
      <p className="profile">{profile}</p>

      <p className="eyebrow eyebrow-spaced">Рекомендации</p>
      <div className="cards">
        {recommendations.map(item => (
          <PerfumeCard key={item.perfume.id} recommendation={item} />
        ))}
      </div>

      <button
        className="btn-primary"
        onClick={() => {
          const initData = window.Telegram?.WebApp?.initData ?? ''
          const base = 'https://aromatype.serveousercontent.com/'
          const url = initData
            ? base + '?tg_init_data=' + encodeURIComponent(initData)
            : base
          window.Telegram?.WebApp?.openLink(url)
        }}
      >
        Перейти в магазин
      </button>

    </div>
  )
}
