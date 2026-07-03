// Contracts with the Go backend. Any change here = change on the backend.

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

export interface CartItem {
  perfume: Perfume
  quantity: number
}

export interface CartResponse {
  items: CartItem[]
}

/** Fields returned by the Telegram Login Widget */
export interface TelegramUser {
  id: number
  first_name: string
  last_name?: string
  username?: string
  photo_url?: string
  auth_date: number
  hash: string
}

export interface PerfumesPage {
  items: Perfume[]
  total: number
  limit: number
  offset: number
}

export interface OrderItem {
  perfume_id: number
  perfume_name: string
  perfume_brand: string
  quantity: number
  amount_cents: number
}

export interface Order {
  id: number
  items: OrderItem[]
  status: string
  amount_cents: number
  currency: string
  phone: string
  email: string
  delivery_address: string
  created_at: string
}

// ── Aroma Type ────────────────────────────────────────────────────────────────

export type AromaTypeKind = 'amplifier' | 'transformer' | 'refiner' | 'reactor'

/** Result returned by the aroma-type survey (mock or real API). */
export interface AromaTypeResult {
  type: AromaTypeKind
  explanation: string
  families: string[]
  recommendations?: Recommendation[]
}

/** Shape of GET /api/v1/aroma-type response. */
export interface AromaTypeResponse {
  has_result: boolean
  type?: AromaTypeKind
  explanation?: string
  families?: string[]
  recommendations?: Recommendation[]
  /** IDs of every catalogue perfume matching this user's aroma type (family + gender) — powers the catalog "подходит твоему аромотипу" marker. */
  matchingPerfumeIds?: number[]
}

export class ApiError extends Error {
  constructor(message: string, public readonly status: number) {
    super(message)
    this.name = 'ApiError'
  }
}
