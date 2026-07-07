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

export interface OrderItemInput {
  perfume_id: number
  quantity: number
  amount_cents: number
}

export function createOrder(
  items: OrderItemInput[],
  currency: string,
  delivery: OrderDelivery,
): Promise<{ order_id: number; status: string }> {
  return webRequest<{ order_id: number; status: string }>('/orders', {
    method: 'POST',
    body: { items, currency, ...delivery },
  })
}

export function cancelOrder(orderId: number): Promise<{ ok: boolean }> {
  return webRequest<{ ok: boolean }>(`/orders/${orderId}`, { method: 'DELETE' })
}

export function payOrder(orderId: number): Promise<{ confirmation_url: string }> {
  return webRequest<{ confirmation_url: string }>(`/orders/${orderId}/pay`, { method: 'POST' })
}

// Confirms a mock payment by hitting the same public webhook a real provider
// would call. Only used by the mock checkout page (see MockProvider on the backend).
export function confirmMockPayment(providerRef: string): Promise<{ ok: boolean }> {
  return webRequest<{ ok: boolean }>('/payments/webhook', {
    method: 'POST',
    body: { event: 'payment.succeeded', object: { id: providerRef } },
  })
}
