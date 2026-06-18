import { webRequest } from './client'
import type { CartResponse } from '../types/api'

export function getCart(): Promise<CartResponse> {
  return webRequest<CartResponse>('/cart')
}

export function addToCart(perfumeId: number): Promise<void> {
  return webRequest<void>('/cart', {
    method: 'POST',
    body: JSON.stringify({ perfume_id: perfumeId }),
  })
}

export function incrementCart(perfumeId: number): Promise<void> {
  return webRequest<void>(`/cart/${perfumeId}/increment`, { method: 'POST' })
}

export function decrementCart(perfumeId: number): Promise<void> {
  return webRequest<void>(`/cart/${perfumeId}/decrement`, { method: 'POST' })
}

export function removeFromCart(perfumeId: number): Promise<void> {
  return webRequest<void>(`/cart/${perfumeId}`, { method: 'DELETE' })
}
