import { webRequest } from './client'
import type { Order } from '../types/api'

export function getOrders(): Promise<{ orders: Order[] }> {
  return webRequest<{ orders: Order[] }>('/orders')
}

export interface OrderDelivery {
  phone: string
  email: string
  delivery_address: string
}

export function createOrder(
  perfumeId: number,
  amountCents: number,
  currency: string,
  delivery: OrderDelivery,
): Promise<{ order_id: number; status: string }> {
  return webRequest<{ order_id: number; status: string }>('/orders', {
    method: 'POST',
    body: { perfume_id: perfumeId, amount_cents: amountCents, currency, ...delivery },
  })
}

export function cancelOrder(orderId: number): Promise<{ ok: boolean }> {
  return webRequest<{ ok: boolean }>(`/orders/${orderId}`, { method: 'DELETE' })
}
