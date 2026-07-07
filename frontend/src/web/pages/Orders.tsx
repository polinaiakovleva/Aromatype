import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { getOrders, cancelOrder, payOrder } from '../../api/orders'
import { Loader } from '../components/Loader'
import { LockIcon } from '../components/icons'
import type { Order } from '../../types/api'

const STATUS_LABELS: Record<string, string> = {
  pending:   'Ожидает',
  paid:      'Оплачен',
  failed:    'Не удался',
  refunded:  'Возвращён',
  cancelled: 'Отменён',
}

function formatPrice(cents: number, currency: string) {
  return new Intl.NumberFormat('ru-RU', { style: 'currency', currency, maximumFractionDigits: 0 }).format(cents / 100)
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' })
}

export function Orders() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const [orders, setOrders] = useState<Order[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [cancelling, setCancelling] = useState<number | null>(null)
  const [confirmingCancel, setConfirmingCancel] = useState<number | null>(null)
  const [paying, setPaying] = useState<number | null>(null)

  function loadOrders() {
    if (!user) return
    setLoading(true)
    getOrders()
      .then(({ orders }) => setOrders(orders))
      .catch((err) => setError(err instanceof Error ? err.message : 'Ошибка загрузки'))
      .finally(() => setLoading(false))
  }

  useEffect(() => { loadOrders() }, [user])

  async function handleCancel(orderId: number) {
    setCancelling(orderId)
    try {
      await cancelOrder(orderId)
      setOrders((prev) => prev.filter((o) => o.id !== orderId))
    } catch {
      setError('Не удалось отменить заказ')
    } finally {
      setCancelling(null)
      setConfirmingCancel(null)
    }
  }

  async function handlePay(orderId: number) {
    setPaying(orderId)
    setError(null)
    try {
      const { confirmation_url } = await payOrder(orderId)
      window.location.href = confirmation_url
    } catch {
      setError('Не удалось перейти к оплате')
      setPaying(null)
    }
  }

  if (!user) {
    return (
      <main className="page">
        <div className="empty-state">
          <span className="empty-state__icon"><LockIcon /></span>
          <p className="empty-state__title">Войдите в аккаунт</p>
          <p className="empty-state__sub">Чтобы увидеть историю заказов, нужно авторизоваться</p>
          <button
            className="btn btn--primary"
            style={{ marginTop: 8 }}
            onClick={() => navigate('/profile')}
          >
            Войти через Telegram
          </button>
        </div>
      </main>
    )
  }

  if (loading) {
    return (
      <main className="page">
        <Loader text="Загружаем заказы…" />
      </main>
    )
  }

  return (
    <main className="page">
      <button className="header__icon-btn page-back-btn" onClick={() => navigate(-1)} aria-label="Назад">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="15 18 9 12 15 6" />
        </svg>
      </button>
      <h1 className="section-title" style={{ marginBottom: 20 }}>Мои заказы</h1>

      {error && (
        <p style={{ color: 'var(--accent)', fontSize: 14, marginBottom: 16 }}>{error}</p>
      )}

      {orders.length === 0 && !error ? (
        <div className="empty-state">
          <span className="empty-state__icon">
            <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
              <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" />
              <polyline points="14 2 14 8 20 8" />
              <line x1="16" y1="13" x2="8" y2="13" />
              <line x1="16" y1="17" x2="8" y2="17" />
            </svg>
          </span>
          <p className="empty-state__title">Заказов пока нет</p>
          <p className="empty-state__sub">Здесь появятся ваши покупки</p>
          <button
            className="btn btn--outline"
            style={{ marginTop: 8 }}
            onClick={() => navigate('/catalog')}
          >
            Перейти в каталог
          </button>
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          {orders.map((order) => (
            <div key={order.id} className="order-card">
              <div className="order-card__row">
                <span className="order-card__id">Заказ #{order.id}</span>
                <span className={`order-card__status order-card__status--${order.status}`}>
                  {STATUS_LABELS[order.status] ?? order.status}
                </span>
              </div>
              <div className="order-card__row">
                <span className="order-card__date">{formatDate(order.created_at)}</span>
                <span className="order-card__price">{formatPrice(order.amount_cents, order.currency)}</span>
              </div>
              <div className="order-card__items">
                {order.items.map((item) => (
                  <div key={item.perfume_id} className="order-card__item">
                    <span className="order-card__item-name">{item.perfume_brand} — {item.perfume_name}</span>
                    <span className="order-card__item-qty">×{item.quantity}</span>
                  </div>
                ))}
              </div>
              {order.delivery_address && (
                <div className="order-card__address">
                  <span className="order-card__address-label">Доставка:</span> {order.delivery_address}
                </div>
              )}
              {order.status === 'pending' && (
                <div className="order-card__actions">
                  <button
                    className="order-card__pay"
                    onClick={() => void handlePay(order.id)}
                    disabled={paying === order.id || cancelling === order.id}
                  >
                    {paying === order.id ? 'Переходим к оплате…' : 'Оплатить'}
                  </button>
                  <button
                    className="order-card__cancel"
                    onClick={() => setConfirmingCancel(order.id)}
                    disabled={cancelling === order.id || paying === order.id}
                  >
                    {cancelling === order.id ? 'Отменяем…' : 'Отменить заказ'}
                  </button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      {confirmingCancel !== null && (
        <div className="confirm-overlay" onClick={() => setConfirmingCancel(null)}>
          <div className="confirm-dialog" onClick={(e) => e.stopPropagation()}>
            <p className="confirm-dialog__title">Отменить заказ #{confirmingCancel}?</p>
            <p className="confirm-dialog__sub">Это действие нельзя отменить.</p>
            <div className="confirm-dialog__actions">
              <button className="btn btn--outline" onClick={() => setConfirmingCancel(null)}>
                Назад
              </button>
              <button
                className="btn btn--primary"
                onClick={() => void handleCancel(confirmingCancel)}
                disabled={cancelling === confirmingCancel}
              >
                {cancelling === confirmingCancel ? 'Отменяем…' : 'Да, отменить'}
              </button>
            </div>
          </div>
        </div>
      )}
    </main>
  )
}
