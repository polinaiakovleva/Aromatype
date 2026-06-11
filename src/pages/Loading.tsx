import { useState, useEffect, useCallback } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import { submitSurvey } from '../api/survey'
import type { SurveyAnswers, SurveyResponse } from '../types/api'
import { ApiError } from '../types/api'
import Loader from '../components/Loader'

interface LoadingState {
  answers: SurveyAnswers
}

function isLoadingState(s: unknown): s is LoadingState {
  return typeof s === 'object' && s !== null && 'answers' in s
}

export default function Loading() {
  const navigate  = useNavigate()
  const location  = useLocation()
  const [error, setError]       = useState<ApiError | Error | null>(null)
  const [retryCount, setRetry]  = useState(0)

  const state = isLoadingState(location.state) ? location.state : null

  useEffect(() => {
    if (!state) {
      navigate('/')
      return
    }

    const { answers } = state
    let cancelled = false

    async function load() {
      setError(null)
      try {
        const data: SurveyResponse = await submitSurvey(answers)
        if (!cancelled) navigate('/results', { state: { data } })
      } catch (err) {
        if (!cancelled) setError(err instanceof Error ? err : new Error(String(err)))
      }
    }

    load()
    return () => { cancelled = true }
  }, [retryCount]) // eslint-disable-line react-hooks/exhaustive-deps

  const handleRetry = useCallback(() => setRetry(n => n + 1), [])

  if (error) {
    return (
      <div className="screen error">
        <p className="error-title">Что-то пошло не так</p>
        <p className="error-msg">{error.message}</p>
        <button className="btn-fallback" onClick={handleRetry}>
          ↻ Попробовать снова
        </button>
        <button className="btn-fallback" style={{ marginTop: 8, background: 'var(--tg-second)', color: 'var(--tg-text)' }} onClick={() => navigate(-1)}>
          ← К опросу
        </button>
      </div>
    )
  }

  return (
    <div className="screen loading">
      <Loader />
      <p className="loading-title">Подбираем ароматы…</p>
      <p className="loading-sub">Анализируем твой образ жизни</p>
    </div>
  )
}
