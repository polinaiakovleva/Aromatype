import { useState, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { STEPS, INITIAL_ANSWERS } from '../constants/survey'
import type { SurveyAnswers, SurveyDraft } from '../types/api'
import { useBackButton } from '../hooks/useTelegram'
import ProgressBar from '../components/ProgressBar'
import SurveyCard from '../components/SurveyCard'

export default function Survey() {
  const navigate = useNavigate()
  const [currentStep, setCurrentStep] = useState(0)
  const [answers, setAnswers] = useState<SurveyDraft>(INITIAL_ANSWERS)

  const step = STEPS[currentStep]

  const handleBack = useCallback(() => {
    if (currentStep > 0) setCurrentStep(prev => prev - 1)
    else                  navigate('/')
  }, [currentStep, navigate])

  useBackButton(handleBack)

  function handleSelect(value: string): void {
    if (step.multi) {
      const current = (answers[step.key] as string[] | null) ?? []
      const updated = current.includes(value)
        ? current.filter(v => v !== value)
        : [...current, value]
      setAnswers({ ...answers, [step.key]: updated })
    } else {
      const newAnswers: SurveyDraft = { ...answers, [step.key]: value }
      setAnswers(newAnswers)
      if (currentStep < STEPS.length - 1) {
        setCurrentStep(prev => prev + 1)
      } else {
        navigate('/loading', { state: { answers: newAnswers as SurveyAnswers } })
      }
    }
  }

  function handleConfirm(): void {
    const newAnswers = { ...answers }
    if (currentStep < STEPS.length - 1) {
      setCurrentStep(prev => prev + 1)
    } else {
      navigate('/loading', { state: { answers: newAnswers as SurveyAnswers } })
    }
  }

  return (
    <div className="screen survey">
      <ProgressBar current={currentStep} total={STEPS.length} />
      <SurveyCard
        question={step.question}
        options={step.options}
        selected={answers[step.key]}
        multi={step.multi}
        onSelect={handleSelect}
        onConfirm={handleConfirm}
      />
    </div>
  )
}
