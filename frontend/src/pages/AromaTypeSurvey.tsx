import { useState, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { AROMA_TYPE_STEPS } from '../constants/aroma-type-survey'
import { useBackButton } from '../hooks/useTelegram'
import ProgressBar from '../components/ProgressBar'
import SurveyCard from '../components/SurveyCard'
import { postAromaTypeSurvey } from '../api/aromaType'
import { AROMA_TYPE_UPDATED_EVENT } from '../constants/events'

export default function AromaTypeSurvey() {
  const navigate = useNavigate()
  const [currentStep, setCurrentStep] = useState(0)
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [loading, setLoading] = useState(false)

  const step = AROMA_TYPE_STEPS[currentStep]
  const selectedLabel = step.options.find(o => o.value === answers[step.key])?.label ?? null

  const handleBack = useCallback(() => {
    if (currentStep > 0) setCurrentStep(prev => prev - 1)
    else navigate('/')
  }, [currentStep, navigate])

  useBackButton(handleBack)

  async function handleSelect(label: string) {
    const option = step.options.find(o => o.label === label)
    if (!option) return
    const newAnswers = { ...answers, [step.key]: option.value }
    setAnswers(newAnswers)

    if (currentStep < AROMA_TYPE_STEPS.length - 1) {
      setCurrentStep(prev => prev + 1)
    } else {
      setLoading(true)
      try {
        const result = await postAromaTypeSurvey(newAnswers)
        // Invalidate the web app's cached aroma type (see AromaTypeContext) so
        // Home/Catalog/Profile pick up the fresh result instead of stale data.
        // No-op in the TMA build, which has no listener for this event.
        window.dispatchEvent(new Event(AROMA_TYPE_UPDATED_EVENT))
        navigate('/aroma-type-result', { state: { result } })
      } catch {
        navigate('/')
      } finally {
        setLoading(false)
      }
    }
  }

  if (loading) {
    return (
      <div className="screen" style={{ alignItems: 'center', justifyContent: 'center' }}>
        <div className="loader-spinner" />
        <p style={{ color: 'var(--text-muted)', marginTop: 16, fontSize: 14 }}>
          Определяем твой аромотип…
        </p>
      </div>
    )
  }

  return (
    <div className="screen survey">
      <ProgressBar current={currentStep} total={AROMA_TYPE_STEPS.length} />
      <SurveyCard
        question={step.question}
        options={step.options.map(o => o.label)}
        selected={selectedLabel}
        onSelect={handleSelect}
      />
    </div>
  )
}
