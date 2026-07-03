import { request, webRequest } from './client'
import type { AromaTypeResponse, AromaTypeResult, AromaTypeKind, Recommendation } from '../types/api'

// Raw shape returned by GET /api/v1/aroma-type and GET /api/web/aroma-type.
// Backend uses snake_case "aroma_type"; the TypeScript interface uses "type".
interface RawAromaTypeResponse {
  has_result: boolean
  aroma_type?: string
  explanation?: string
  families?: string[]
  recommendations?: Recommendation[]
  matching_perfume_ids?: number[]
}

function mapAromaTypeResponse(raw: RawAromaTypeResponse): AromaTypeResponse {
  return {
    has_result: raw.has_result,
    type: raw.aroma_type as AromaTypeKind | undefined,
    explanation: raw.explanation,
    families: raw.families,
    recommendations: raw.recommendations,
    matchingPerfumeIds: raw.matching_perfume_ids ?? [],
  }
}

/**
 * GET /api/v1/aroma-type — TMA context (initData auth).
 */
export async function getAromaType(): Promise<AromaTypeResponse> {
  try {
    const raw = await request<RawAromaTypeResponse>('/aroma-type')
    return mapAromaTypeResponse(raw)
  } catch {
    return { has_result: false }
  }
}

/**
 * GET /api/web/aroma-type — web marketplace context (JWT auth).
 * Used by the web Profile page where TMA initData is not available.
 */
export async function getWebAromaType(): Promise<AromaTypeResponse> {
  try {
    const raw = await webRequest<RawAromaTypeResponse>('/aroma-type')
    return mapAromaTypeResponse(raw)
  } catch {
    return { has_result: false }
  }
}

/**
 * POST /api/v1/aroma-type/survey — TMA context.
 * Submits 8 answers, returns classified aroma type with explanation, families, and recommendations.
 */
export async function postAromaTypeSurvey(answers: Record<string, string>): Promise<AromaTypeResult> {
  const raw = await request<{
    aroma_type: string
    explanation: string
    families: string[]
    recommendations: AromaTypeResult['recommendations']
    scores: Record<string, number>
  }>('/aroma-type/survey', {
    method: 'POST',
    body: answers,
  })
  return {
    type: raw.aroma_type as AromaTypeKind,
    explanation: raw.explanation,
    families: raw.families ?? [],
    recommendations: raw.recommendations ?? [],
  }
}
