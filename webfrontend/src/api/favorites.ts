import { webRequest } from './client'
import type { Perfume } from '../types/api'

export function getFavorites(): Promise<Perfume[]> {
  return webRequest<Perfume[]>('/favorites')
}

export function addFavorite(perfumeId: number): Promise<void> {
  return webRequest<void>('/favorites', {
    method: 'POST',
    body: JSON.stringify({ perfume_id: perfumeId }),
  })
}

export function removeFavorite(perfumeId: number): Promise<void> {
  return webRequest<void>(`/favorites/${perfumeId}`, { method: 'DELETE' })
}
