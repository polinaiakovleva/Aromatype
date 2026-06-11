// Контракт с Go-бэком. Любое изменение здесь = изменение в API на беке.
// Этот файл — точка истины для общения с бэком.

export interface SurveyAnswers {
  lifestyle: string
  mood: string
  occasion: string
  season: string
  intensity: string
}

// Промежуточное состояние во время прохождения опроса
export type SurveyDraft = {
  [K in keyof SurveyAnswers]: string | null
}

export interface Perfume {
  id: number
  name: string
  brand: string
  notes: string[]
  reason: string
}

export interface SurveyResponse {
  profile: string
  recommendations: Perfume[]
}

// Кастомная ошибка с HTTP-статусом
export class ApiError extends Error {
  constructor(message: string, public status: number) {
    super(message)
    this.name = 'ApiError'
  }
}
