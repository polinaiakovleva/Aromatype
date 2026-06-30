import { useEffect, useRef, useState } from 'react'
import type { PointerEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { useCart } from '../context/CartContext'
import { Loader } from './Loader'
import { BottleIcon, BagIcon } from './icons'
import { createOrder, type OrderDelivery } from '../../api/orders'
import { useAuth } from '../context/AuthContext'

const COLLAPSED_RATIO = 0.85

function collapsedHeight(): number {
  return window.innerHeight * COLLAPSED_RATIO
}

function expandedHeight(): number {
  return window.innerHeight
}

type Step = 'cart' | 'delivery' | 'confirmed'

export function CartSheet() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const { open, closeCart, items, total, loading, increment, decrement, remove } = useCart()
  const [expanded, setExpanded] = useState(false)
  const [step, setStep] = useState<Step>('cart')
  const [ordering, setOrdering] = useState(false)
  const [orderError, setOrderError] = useState<string | null>(null)
  const [delivery, setDelivery] = useState<OrderDelivery>({
    phone: '',
    email: '',
    delivery_address: '',
  })
  const sheetRef = useRef<HTMLDivElement>(null)
  const dragStartY = useRef(0)
  const dragStartHeight = useRef(0)
  const dragDeltaY = useRef(0)
  const isDragging = useRef(false)

  useEffect(() => {
    if (open) {
      document.body.style.overflow = 'hidden'
    } else {
      document.body.style.overflow = ''
      setExpanded(false)
      setStep('cart')
      setOrderError(null)
    }
    return () => { document.body.style.overflow = '' }
  }, [open])

  useEffect(() => {
    if (!open || !sheetRef.current || isDragging.current) return
    sheetRef.current.style.height = `${expanded ? expandedHeight() : collapsedHeight()}px`
  }, [open, expanded])

  function onPointerDown(e: PointerEvent) {
    if (!sheetRef.current) return
    isDragging.current = true
    dragStartY.current = e.clientY
    dragStartHeight.current = sheetRef.current.getBoundingClientRect().height
    dragDeltaY.current = 0
    e.currentTarget.setPointerCapture(e.pointerId)
    sheetRef.current.style.transition = 'none'
  }

  function onPointerMove(e: PointerEvent) {
    if (!isDragging.current || !sheetRef.current) return
    dragDeltaY.current = e.clientY - dragStartY.current
    const newHeight = Math.max(0, Math.min(dragStartHeight.current - dragDeltaY.current, expandedHeight()))
    sheetRef.current.style.height = `${newHeight}px`
  }

  function endDrag() {
    if (!isDragging.current || !sheetRef.current) return
    isDragging.current = false
    const sheet = sheetRef.current
    const finalHeight = Math.max(0, dragStartHeight.current - dragDeltaY.current)
    const collapsedH = collapsedHeight()

    sheet.style.transition = 'height 0.25s ease, transform 0.22s ease'

    const draggedDownPastClose = dragDeltaY.current > 100 || finalHeight < collapsedH * 0.45
    if (draggedDownPastClose) {
      sheet.style.height = '0px'
      sheet.style.transform = 'translateX(-50%) translateY(40px)'
      setTimeout(closeCart, 220)
    } else {
      const goExpanded = finalHeight > (collapsedH + expandedHeight()) / 2
      setExpanded(goExpanded)
      sheet.style.height = `${goExpanded ? expandedHeight() : collapsedH}px`
    }
    dragDeltaY.current = 0
  }

  function onPointerUp(e: PointerEvent) {
    if (e.currentTarget.hasPointerCapture(e.pointerId)) {
      e.currentTarget.releasePointerCapture(e.pointerId)
    }
    endDrag()
  }

  async function handleCheckout() {
    setOrdering(true)
    setOrderError(null)
    try {
      for (const item of items) {
        const amountCents = Math.round(item.perfume.price * item.quantity * 100)
        await createOrder(item.perfume.id, amountCents, 'RUB', delivery)
      }
      setStep('confirmed')
    } catch {
      setOrderError('Не удалось оформить заказ. Попробуйте ещё раз.')
    } finally {
      setOrdering(false)
    }
  }

  const TITLES: Record<Step, string> = {
    cart: 'Корзина',
    delivery: 'Доставка',
    confirmed: 'Заказ оформлен',
  }

  if (!open) return null

  return (
    <>
      <div className="cart-overlay" onClick={closeCart} />
      <div ref={sheetRef} className="cart-sheet" role="dialog" aria-label="Корзина">
        <div
          className="cart-sheet__handle"
          onPointerDown={onPointerDown}
          onPointerMove={onPointerMove}
          onPointerUp={onPointerUp}
          onPointerCancel={onPointerUp}
        />

        <div className="cart-sheet__header">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            {step === 'delivery' && (
              <button className="cart-sheet__back" onClick={() => setStep('cart')} aria-label="Назад">
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <polyline points="15 18 9 12 15 6" />
                </svg>
              </button>
            )}
            <h2 className="cart-sheet__title">{TITLES[step]}</h2>
          </div>
          <button className="cart-sheet__close" onClick={closeCart} aria-label="Закрыть">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <line x1="3" y1="3" x2="21" y2="21" />
              <line x1="21" y1="3" x2="3" y2="21" />
            </svg>
          </button>
        </div>

        {step === 'cart' && (
          <>
            <div className="cart-sheet__body">
              {loading ? (
                <Loader text="Загружаем корзину…" />
              ) : items.length === 0 ? (
                <div className="cart-empty">
                  <span className="cart-empty__icon"><BagIcon size={48} /></span>
                  <p className="cart-empty__text">Корзина пуста</p>
                </div>
              ) : (
                items.map((item) => (
                  <div key={item.perfume.id} className="cart-item">
                    {item.perfume.image_url ? (
                      <img src={item.perfume.image_url} alt={item.perfume.name} className="cart-item__img" />
                    ) : (
                      <div className="cart-item__img-placeholder"><BottleIcon size={36} /></div>
                    )}
                    <div className="cart-item__info">
                      <p className="cart-item__brand">{item.perfume.brand}</p>
                      <p className="cart-item__name">{item.perfume.name}</p>
                      <p className="cart-item__price">{(item.perfume.price * item.quantity).toLocaleString('ru-RU')} ₽</p>
                    </div>
                    <div className="cart-item__qty">
                      <button
                        className="cart-item__qty-btn"
                        onClick={() => { if (item.quantity <= 1) void remove(item.perfume.id); else void decrement(item.perfume.id) }}
                        aria-label="Уменьшить"
                      >
                        {item.quantity <= 1 ? '✕' : '−'}
                      </button>
                      <span className="cart-item__qty-num">{item.quantity}</span>
                      <button className="cart-item__qty-btn" onClick={() => void increment(item.perfume.id)} aria-label="Увеличить">+</button>
                    </div>
                  </div>
                ))
              )}
            </div>

            {items.length > 0 && (
              <div className="cart-sheet__footer">
                <div className="cart-sheet__total">
                  <span className="cart-sheet__total-label">Итого</span>
                  <span className="cart-sheet__total-price">{total.toLocaleString('ru-RU')} ₽</span>
                </div>
                <button className="btn btn--primary btn--full" onClick={() => setStep('delivery')}>
                  Оформить заказ
                </button>
              </div>
            )}
          </>
        )}

        {step === 'delivery' && (
          <>
            <div className="cart-sheet__body">
              <div className="delivery-form">
                <label className="delivery-form__label">
                  Телефон
                  <input
                    className="delivery-form__input"
                    type="tel"
                    placeholder="+7 900 000 00 00"
                    value={delivery.phone}
                    onChange={(e) => setDelivery((d) => ({ ...d, phone: e.target.value }))}
                  />
                </label>
                <label className="delivery-form__label">
                  Email
                  <input
                    className="delivery-form__input"
                    type="email"
                    placeholder="you@example.com"
                    value={delivery.email}
                    onChange={(e) => setDelivery((d) => ({ ...d, email: e.target.value }))}
                  />
                </label>
                <label className="delivery-form__label">
                  Адрес доставки
                  <textarea
                    className="delivery-form__input delivery-form__textarea"
                    placeholder="Город, улица, дом, квартира, индекс"
                    value={delivery.delivery_address}
                    onChange={(e) => setDelivery((d) => ({ ...d, delivery_address: e.target.value }))}
                    rows={3}
                  />
                </label>

                {user?.first_name && (
                  <p className="delivery-form__hint">
                    Заказ будет привязан к аккаунту {user.first_name}
                    {user.username ? ` (@${user.username})` : ''}
                  </p>
                )}
              </div>
            </div>

            <div className="cart-sheet__footer">
              {orderError && <p className="cart-sheet__error">{orderError}</p>}
              <div className="cart-sheet__total">
                <span className="cart-sheet__total-label">Итого</span>
                <span className="cart-sheet__total-price">{total.toLocaleString('ru-RU')} ₽</span>
              </div>
              <button
                className="btn btn--primary btn--full"
                onClick={() => void handleCheckout()}
                disabled={ordering || !delivery.phone || !delivery.email || !delivery.delivery_address}
              >
                {ordering ? 'Оформляем…' : 'Подтвердить заказ'}
              </button>
            </div>
          </>
        )}

        {step === 'confirmed' && (
          <div className="cart-sheet__body cart-confirmation">
            <div className="cart-confirmation__icon">
              <svg width="56" height="56" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
                <path d="M22 11.08V12a10 10 0 11-5.93-9.14" />
                <polyline points="22 4 12 14.01 9 11.01" />
              </svg>
            </div>
            <p className="cart-confirmation__title">Заказ принят</p>
            <p className="cart-confirmation__sub">
              Детали отправим на {delivery.email}
            </p>
            <button
              className="btn btn--primary btn--full"
              style={{ marginTop: 24 }}
              onClick={() => { closeCart(); navigate('/orders') }}
            >
              Мои заказы
            </button>
          </div>
        )}
      </div>
    </>
  )
}
