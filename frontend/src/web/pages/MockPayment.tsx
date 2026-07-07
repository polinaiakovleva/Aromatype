import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { confirmMockPayment } from '../../api/orders'

// MOCK CHECKOUT PAGE — stands in for a real payment gateway's redirect page.
// No real money moves here; it exists so the order flow can be demoed end to
// end before a YooKassa merchant account is activated (see docs/customer-handover.md).
function formatAmount(cents: number) {
  return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 0 }).format(cents / 100)
}

export function MockPayment() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const order = params.get('order') ?? ''
  const amount = Number(params.get('amount') ?? 0)
  const ref = params.get('ref') ?? ''
  const [status, setStatus] = useState<'idle' | 'processing' | 'error'>('idle')

  async function handlePay() {
    setStatus('processing')
    await new Promise((resolve) => setTimeout(resolve, 2000))
    try {
      await confirmMockPayment(ref)
      navigate('/orders', { replace: true })
    } catch {
      setStatus('error')
    }
  }

  return (
    <main className="page">
      <div className="checkout-summary" style={{ marginTop: 40 }}>
        <p className="section-title" style={{ marginBottom: 8 }}>Тестовая оплата</p>
        <p style={{ color: 'var(--text-muted)', fontSize: 14, marginBottom: 20 }}>
          Демо-страница оплаты. Реальное списание средств не происходит.
        </p>
        <div className="checkout-summary__item">
          <span className="checkout-summary__name">Заказ №{order}</span>
        </div>
        <div className="checkout-summary__total">
          <span>К оплате</span>
          <span>{formatAmount(amount)}</span>
        </div>
      </div>

      {status === 'error' && (
        <p className="checkout-error">Не удалось подтвердить оплату. Попробуйте ещё раз.</p>
      )}

      <button
        className="btn btn--primary btn--full"
        style={{ marginTop: 24 }}
        onClick={() => void handlePay()}
        disabled={status === 'processing' || !ref}
      >
        {status === 'processing' ? 'Обрабатываем оплату…' : 'Оплатить'}
      </button>
    </main>
  )
}
