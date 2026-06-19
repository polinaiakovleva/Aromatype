import { request } from './client'
import type { Perfume } from '../types/api'

export function listPerfumes(): Promise<Perfume[]> {
  return request<Perfume[]>('/perfumes')
}

export function getPerfume(id: number): Promise<Perfume> {
  return request<Perfume>(`/perfumes/${id}`)
}
