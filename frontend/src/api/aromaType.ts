import { request, webRequest } from './client'
import type { AromaTypeResponse, AromaTypeResult, AromaTypeKind } from '../types/api'

/**
 * GET /api/v1/aroma-type — TMA context (initData auth).
 */
export async function getAromaType(): Promise<AromaTypeResponse> {
  try {
    return await request<AromaTypeResponse>('/aroma-type')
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
    return await webRequest<AromaTypeResponse>('/aroma-type')
  } catch {
    return { has_result: false }
  }
}

/**
 * POST /api/v1/aroma-type/survey — TMA context.
 * Submits 7 answers, returns classified aroma type with explanation, families, and recommendations.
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
