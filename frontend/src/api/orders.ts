import { webRequest } from './client'
import type { Order } from '../types/api'

export function getOrders(): Promise<{ orders: Order[] }> {
  return webRequest<{ orders: Order[] }>('/orders')
}
