import { useEffect, useRef, useState } from 'react'
import { useCart } from '../context/CartContext'
import { Loader } from './Loader'
import { BottleIcon, BagIcon } from './icons'

export function CartSheet() {
  const { open, closeCart, items, total, loading, increment, decrement, remove } = useCart()
  const [expanded, setExpanded] = useState(false)
  const sheetRef = useRef<HTMLDivElement>(null)
  const touchStartY = useRef(0)
  const touchDeltaY = useRef(0)

  useEffect(() => {
    if (open) {
      document.body.style.overflow = 'hidden'
    } else {
      document.body.style.overflow = ''
      setExpanded(false)
    }
    return () => { document.body.style.overflow = '' }
  }, [open])

  function onTouchStart(e: React.TouchEvent) {
    touchStartY.current = e.touches[0].clientY
    touchDeltaY.current = 0
  }

  function onTouchMove(e: React.TouchEvent) {
    touchDeltaY.current = e.touches[0].clientY - touchStartY.current
    if (sheetRef.current) {
      const clamp = Math.max(-60, Math.min(touchDeltaY.current, 200))
      sheetRef.current.style.transform = `translateX(-50%) translateY(${clamp}px)`
    }
  }

  function onTouchEnd() {
    if (sheetRef.current) {
      sheetRef.current.style.transform = ''
    }
    if (touchDeltaY.current > 80) {
      closeCart()
    } else if (touchDeltaY.current < -40) {
      setExpanded(true)
    } else if (touchDeltaY.current > 40 && expanded) {
      setExpanded(false)
    }
  }

  if (!open) return null

  return (
    <>
      <div className="cart-overlay" onClick={closeCart} />
      <div
        ref={sheetRef}
        className={`cart-sheet${expanded ? ' cart-sheet--expanded' : ''}`}
        role="dialog"
        aria-label="Корзина"
      >
        <div
          className="cart-sheet__handle"
          onTouchStart={onTouchStart}
          onTouchMove={onTouchMove}
          onTouchEnd={onTouchEnd}
        />

        <div className="cart-sheet__header">
          <h2 className="cart-sheet__title">Корзина</h2>
          <button className="cart-sheet__close" onClick={closeCart} aria-label="Закрыть">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <line x1="3" y1="3" x2="21" y2="21" />
              <line x1="21" y1="3" x2="3" y2="21" />
            </svg>
          </button>
        </div>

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
            <button className="btn btn--primary btn--full">Оформить заказ</button>
          </div>
        )}
      </div>
    </>
  )
}
