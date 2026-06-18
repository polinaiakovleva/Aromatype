import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { submitSurvey } from '../api/survey'
import { Loader } from '../components/Loader'
import { BottleIcon } from '../components/icons'
import { useCart } from '../context/CartContext'
import type { SurveyDraft, SurveyAnswers, SurveyResponse, Recommendation } from '../types/api'

interface Step {
  key: keyof SurveyAnswers
  question: string
  options: string[]
  multi?: boolean
}

const STEPS: Step[] = [
  {
    key: 'gender',
    question: 'Укажи свой пол',
    options: ['Женский', 'Мужской', 'Не важно'],
  },
  {
    key: 'occasion',
    question: 'Для какого случая',
    options: ['Повседневный (работа, прогулки)', 'Романтический вечер', 'Особое событие', 'Спорт и активный отдых', 'Деловая обстановка'],
  },
  {
    key: 'season',
    question: 'Время года',
    options: ['Весна', 'Лето', 'Осень', 'Зима', 'Универсальное'],
  },
  {
    key: 'mood',
    question: 'Желаемый образ',
    options: ['Свежий и чистый', 'Соблазнительный и чувственный', 'Уютный и тёплый', 'Яркий и дерзкий', 'Природный и земной'],
  },
  {
    key: 'intensity',
    question: 'Стойкость',
    options: ['Едва уловимый', 'Заметный, но ненавязчивый', 'Стойкий и насыщенный', 'Чтобы все оборачивались'],
  },
  {
    key: 'families',
    question: 'Какие ароматы тебе близки',
    options: ['Цветочные', 'Древесные', 'Цитрусовые', 'Восточные и пряные', 'Водные и морские', 'Гурманские и сладкие', 'Мускусные и пудровые', 'Зелёные и травяные'],
    multi: true,
  },
]

const INITIAL: SurveyDraft = {
  gender: null, occasion: null, season: null, mood: null, intensity: null, families: null,
}

type Phase = 'survey' | 'loading' | 'results'

export function Survey() {
  const navigate = useNavigate()
  const { add } = useCart()

  const [step, setStep] = useState(0)
  const [answers, setAnswers] = useState<SurveyDraft>(INITIAL)
  const [phase, setPhase] = useState<Phase>('survey')
  const [results, setResults] = useState<SurveyResponse | null>(null)
  const [error, setError] = useState<string | null>(null)

  const current = STEPS[step]!
  const progress = ((step) / STEPS.length) * 100

  function select(option: string) {
    if (current.multi) {
      const prev = (answers.families as string[] | null) ?? []
      const next = prev.includes(option)
        ? prev.filter((o) => o !== option)
        : [...prev, option]
      setAnswers((a) => ({ ...a, families: next }))
    } else {
      setAnswers((a) => ({ ...a, [current.key]: option }))
    }
  }

  function isSelected(option: string): boolean {
    if (current.multi) {
      return ((answers.families as string[] | null) ?? []).includes(option)
    }
    return answers[current.key] === option
  }

  function canProceed(): boolean {
    if (current.multi) return ((answers.families as string[] | null) ?? []).length > 0
    return answers[current.key] !== null
  }

  async function handleNext() {
    if (step < STEPS.length - 1) {
      setStep((s) => s + 1)
      return
    }
    // Submit
    setPhase('loading')
    setError(null)
    try {
      const payload: SurveyAnswers = {
        gender:    answers.gender!,
        occasion:  answers.occasion!,
        season:    answers.season!,
        mood:      answers.mood!,
        intensity: answers.intensity!,
        families:  answers.families as string[],
      }
      const res = await submitSurvey(payload)
      setResults(res)
      setPhase('results')
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Что-то пошло не так')
      setPhase('survey')
    }
  }

  function handleBack() {
    if (step > 0) setStep((s) => s - 1)
  }

  function handleReset() {
    setStep(0)
    setAnswers(INITIAL)
    setResults(null)
    setPhase('survey')
    setError(null)
  }

  /* ─── Loading ─── */
  if (phase === 'loading') {
    return (
      <main className="page">
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', minHeight: 'calc(100vh - 160px)', gap: 20 }}>
          <div className="loader-spinner" style={{ width: 48, height: 48, borderWidth: 4 }} />
          <p style={{ fontFamily: 'var(--font-serif)', fontSize: 22, textAlign: 'center' }}>
            Подбираем ароматы…
          </p>
          <p style={{ fontSize: 14, color: 'var(--text-muted)', textAlign: 'center' }}>
            Это займёт около 10–20 секунд
          </p>
        </div>
      </main>
    )
  }

  /* ─── Results ─── */
  if (phase === 'results' && results) {
    return (
      <main className="page">
        <div className="result-profile-card">
          <p className="result-profile-label">Твой ароматический профиль</p>
          <p className="result-profile-text">{results.profile}</p>
        </div>

        <h2 className="section-title" style={{ marginBottom: 16 }}>Рекомендации</h2>

        {results.recommendations.map((rec: Recommendation, i: number) => (
          <ResultCard key={rec.perfume.id} rec={rec} index={i} onAdd={add} onOpen={() => navigate(`/perfume/${rec.perfume.id}`)} />
        ))}

        <button
          className="btn btn--ghost btn--full"
          style={{ marginTop: 16 }}
          onClick={handleReset}
        >
          Пройти тест заново
        </button>
      </main>
    )
  }

  /* ─── Survey ─── */
  return (
    <main className="survey-page">
      <p className="survey-progress-label">
        Вопрос {step + 1} из {STEPS.length}
      </p>
      <div className="survey-progress-track">
        <div className="survey-progress-fill" style={{ width: `${progress}%` }} />
      </div>

      <h2 className="survey-question">{current.question}</h2>

      {error && (
        <div style={{ background: '#fde8e8', borderRadius: 'var(--radius-md)', padding: '12px 16px', marginBottom: 16, fontSize: 14, color: '#c0392b' }}>
          {error}
        </div>
      )}

      <div className="survey-options">
        {current.options.map((opt) => (
          <button
            key={opt}
            className={`survey-option${isSelected(opt) ? ' survey-option--selected' : ''}`}
            onClick={() => select(opt)}
          >
            {opt}
          </button>
        ))}
      </div>

      <div className="survey-footer">
        {step > 0 && (
          <button className="btn btn--ghost" onClick={handleBack} style={{ flex: 1 }}>
            Назад
          </button>
        )}
        <button
          className="btn btn--primary"
          style={{ flex: 2 }}
          disabled={!canProceed()}
          onClick={() => void handleNext()}
        >
          {step < STEPS.length - 1 ? 'Далее' : 'Подобрать аромат'}
        </button>
      </div>
    </main>
  )
}

function ResultCard({
  rec, index, onAdd, onOpen,
}: {
  rec: Recommendation
  index: number
  onAdd: (id: number) => Promise<void>
  onOpen: () => void
}) {
  const [adding, setAdding] = useState(false)

  async function handleAdd() {
    setAdding(true)
    try { await onAdd(rec.perfume.id) } finally { setAdding(false) }
  }

  const colors = ['#f5e8e4', '#e8f0e0', '#e8e0f0']
  const bg = colors[index % colors.length]

  return (
    <div className="result-card" style={{ background: bg, border: 'none', marginBottom: 12 }}>
      {rec.perfume.image_url ? (
        <img src={rec.perfume.image_url} alt={rec.perfume.name} className="result-card__img" />
      ) : (
        <div className="result-card__img-placeholder"><BottleIcon size={48} /></div>
      )}
      <div className="result-card__body">
        <p className="result-card__brand">{rec.perfume.brand}</p>
        <p className="result-card__name">{rec.perfume.name}</p>
        <p className="result-card__reason">{rec.reason}</p>
        <div style={{ display: 'flex', gap: 8 }}>
          <button className="btn btn--ghost" style={{ flex: 1 }} onClick={onOpen}>
            Подробнее
          </button>
          <button
            className="btn btn--primary"
            style={{ flex: 1 }}
            disabled={adding}
            onClick={() => void handleAdd()}
          >
            {adding ? '…' : 'В корзину'}
          </button>
        </div>
      </div>
    </div>
  )
}
