import type { SurveyAnswers, SurveyDraft } from '../types/api'

export interface Step {
  key: keyof SurveyAnswers
  question: string
  options: string[]
}

export const STEPS: Step[] = [
  {
    key: 'lifestyle',
    question: 'Какой у тебя ритм жизни?',
    options: ['Активный', 'Спокойный', 'Переменчивый'],
  },
  {
    key: 'mood',
    question: 'Какое настроение хочешь передать?',
    options: ['Свежесть', 'Тепло', 'Загадочность', 'Нежность'],
  },
  {
    key: 'occasion',
    question: 'Для каких случаев носишь аромат?',
    options: ['Каждый день', 'Работа', 'Особый вечер', 'Спорт'],
  },
  {
    key: 'season',
    question: 'Любимый сезон?',
    options: ['Весна', 'Лето', 'Осень', 'Зима'],
  },
  {
    key: 'intensity',
    question: 'Желаемая интенсивность аромата?',
    options: ['Лёгкий след', 'Умеренный', 'Насыщенный'],
  },
]

export const INITIAL_ANSWERS: SurveyDraft = {
  lifestyle: null,
  mood:      null,
  occasion:  null,
  season:    null,
  intensity: null,
}
