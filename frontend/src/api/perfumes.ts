import { request } from './client'
import type { Perfume, PerfumesPage } from '../types/api'

export function listPerfumes(): Promise<Perfume[]> {
  return request<Perfume[]>('/perfumes')
}

export function listPerfumesPaged(limit: number, offset: number): Promise<PerfumesPage> {
  return request<PerfumesPage>(`/perfumes?limit=${limit}&offset=${offset}`)
}

export function getPerfume(id: number): Promise<Perfume> {
  return request<Perfume>(`/perfumes/${id}`)
}
