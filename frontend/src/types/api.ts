// Контракт с Go-бэком. Любое изменение здесь = изменение в API на беке.
// Этот файл — точка истины для общения с бэком.

export interface SurveyAnswers {
  gender: string
  occasion: string
  season: string
  mood: string
  intensity: string
  families: string[]
}

export type SurveyDraft = {
  [K in keyof SurveyAnswers]: K extends 'families' ? string[] | null : string | null
}

export interface Perfume {
  id: number
  name: string
  brand: string
  image_url: string
  description: string
  gender: string
  price: number
  accords: string[]
  notes_top: string[]
  notes_middle: string[]
  notes_base: string[]
}

export interface Recommendation {
  perfume: Perfume
  reason: string
}

export interface SurveyResponse {
  profile: string
  recommendations: Recommendation[]
}

// Кастомная ошибка с HTTP-статусом
export class ApiError extends Error {
  constructor(message: string, public status: number) {
    super(message)
    this.name = 'ApiError'
  }
}
