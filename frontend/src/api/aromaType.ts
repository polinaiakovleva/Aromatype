import { request } from './client'
import type { AromaTypeResponse } from '../types/api'

/**
 * GET /api/v1/aroma-type
 * Returns the stored aroma-type result for the authenticated user.
 * Uses the TMA initData header (attached automatically by the publicApi interceptor).
 * Returns null if the endpoint is not yet implemented (404) — treat as no result.
 */
export async function getAromaType(): Promise<AromaTypeResponse> {
  try {
    return await request<AromaTypeResponse>('/aroma-type')
  } catch {
    // Endpoint not yet available — return no result gracefully
    return { has_result: false }
  }
}
