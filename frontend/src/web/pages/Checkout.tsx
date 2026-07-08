import { useState, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { useCart } from '../context/CartContext'
import { useAuth } from '../context/AuthContext'
import { createOrder } from '../../api/orders'

function normalizePhone(raw: string): string {
  const digits = raw.replace(/\D/g, '')
  const normalized = digits.startsWith('8') ? '7' + digits.slice(1)
    : digits.startsWith('7') ? digits
    : '7' + digits
  const limited = normalized.slice(0, 11)
  if (limited.length <= 1) return '+7'
  if (limited.length <= 4) return `+7 ${limited.slice(1)}`
  if (limited.length <= 7) return `+7 ${limited.slice(1, 4)} ${limited.slice(4)}`
  if (limited.length <= 9) return `+7 ${limited.slice(1, 4)} ${limited.slice(4, 7)}-${limited.slice(7)}`
  return `+7 ${limited.slice(1, 4)} ${limited.slice(4, 7)}-${limited.slice(7, 9)}-${limited.slice(9)}`
}

export function Checkout() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const { items, total, clear } = useCart()
  const [phone, setPhone] = useState('+7')
  const [email, setEmail] = useState('')
  const [address, setAddress] = useState('')
  const [ordering, setOrdering] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const formRef = useRef<HTMLDivElement>(null)

  if (!user) {
    navigate('/profile')
    return null
  }

  if (items.length === 0) {
    navigate('/')
    return null
  }

  const rawDigits = phone.replace(/\D/g, '')
  const phoneValid = rawDigits.length === 11
  const canSubmit = phoneValid && email.includes('@') && address.trim().length > 0

  function handlePhoneChange(value: string) {
    if (value === '' || value === '+') {
      setPhone('+7')
      return
    }
    setPhone(normalizePhone(value))
  }

  async function handleSubmit() {
    setOrdering(true)
    setError(null)
    try {
      const delivery = {
        phone: phone.replace(/\s|-/g, ''),
        email,
        delivery_address: address,
      }
      const orderItems = items.map((item) => ({
        perfume_id: item.perfume.id,
        quantity: item.quantity,
        amount_cents: Math.round(item.perfume.price * item.quantity * 100),
      }))
      await createOrder(orderItems, 'RUB', delivery)
      try {
        await clear()
      } catch {
        // Order already succeeded — a failed cart cleanup shouldn't block navigation.
      }
      navigate('/orders', { state: { ordered: true } })
    } catch {
      setError('Не удалось оформить заказ. Попробуйте ещё раз.')
    } finally {
      setOrdering(false)
    }
  }

  return (
    <main className="page checkout-page">
      <button className="checkout-back" onClick={() => navigate(-1)} aria-label="Назад">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="15 18 9 12 15 6" />
        </svg>
        Назад
      </button>

      <h1 className="section-title" style={{ marginBottom: 24 }}>Оформление заказа</h1>

      <div className="checkout-summary">
        {items.map((item) => (
          <div key={item.perfume.id} className="checkout-summary__item">
            <span className="checkout-summary__name">{item.perfume.brand} — {item.perfume.name}</span>
            <span className="checkout-summary__qty">×{item.quantity}</span>
            <span className="checkout-summary__price">{(item.perfume.price * item.quantity).toLocaleString('ru-RU')} ₽</span>
          </div>
        ))}
        <div className="checkout-summary__total">
          <span>Итого</span>
          <span>{total.toLocaleString('ru-RU')} ₽</span>
        </div>
      </div>

      <div className="delivery-form" ref={formRef}>
        <label className="delivery-form__label">
          Телефон
          <input
            className="delivery-form__input"
            type="tel"
            inputMode="tel"
            value={phone}
            onChange={(e) => handlePhoneChange(e.target.value)}
            onFocus={(e) => e.target.scrollIntoView({ behavior: 'smooth', block: 'center' })}
          />
        </label>

        <label className="delivery-form__label">
          Email
          <input
            className="delivery-form__input"
            type="email"
            inputMode="email"
            placeholder="you@example.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            onFocus={(e) => e.target.scrollIntoView({ behavior: 'smooth', block: 'center' })}
          />
        </label>

        <label className="delivery-form__label">
          Адрес доставки
          <textarea
            className="delivery-form__input delivery-form__textarea"
            placeholder="Город, улица, дом, квартира, индекс"
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            onFocus={(e) => e.target.scrollIntoView({ behavior: 'smooth', block: 'center' })}
            rows={3}
          />
        </label>
      </div>

      {error && <p className="checkout-error">{error}</p>}

      <button
        className="btn btn--primary btn--full"
        style={{ marginTop: 24 }}
        onClick={() => void handleSubmit()}
        disabled={!canSubmit || ordering}
      >
        {ordering ? 'Оформляем…' : 'Подтвердить заказ'}
      </button>
    </main>
  )
}
