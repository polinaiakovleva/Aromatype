import { useState, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { AROMA_TYPE_STEPS } from '../constants/aroma-type-survey'
import { useBackButton } from '../hooks/useTelegram'
import ProgressBar from '../components/ProgressBar'
import SurveyCard from '../components/SurveyCard'
import { mockAromaTypeSurvey } from '../api/mocks/aromaType'

export default function AromaTypeSurvey() {
  const navigate = useNavigate()
  const [currentStep, setCurrentStep] = useState(0)
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [loading, setLoading] = useState(false)

  const step = AROMA_TYPE_STEPS[currentStep]

  const handleBack = useCallback(() => {
    if (currentStep > 0) setCurrentStep(prev => prev - 1)
    else navigate('/')
  }, [currentStep, navigate])

  useBackButton(handleBack)

  async function handleSelect(value: string) {
    const newAnswers = { ...answers, [step.key]: value }
    setAnswers(newAnswers)

    if (currentStep < AROMA_TYPE_STEPS.length - 1) {
      setCurrentStep(prev => prev + 1)
    } else {
      setLoading(true)
      try {
        const result = await mockAromaTypeSurvey(newAnswers)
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
        options={step.options}
        selected={answers[step.key] ?? null}
        onSelect={handleSelect}
      />
    </div>
  )
}
