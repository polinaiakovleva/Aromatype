import { useEffect } from 'react'
import { useCart } from '../context/CartContext'
import { Loader } from './Loader'
import { BottleIcon, BagIcon } from './icons'

export function CartSheet() {
  const { open, closeCart, items, total, loading, increment, decrement, remove } = useCart()

  // Блокируем скролл body когда корзина открыта
  useEffect(() => {
    if (open) {
      document.body.style.overflow = 'hidden'
    } else {
      document.body.style.overflow = ''
    }
    return () => { document.body.style.overflow = '' }
  }, [open])

  if (!open) return null

  return (
    <>
      <div className="cart-overlay" onClick={closeCart} />
      <div className="cart-sheet" role="dialog" aria-label="Корзина">
        <div className="cart-sheet__handle" />

        <div className="cart-sheet__header">
          <h2 className="cart-sheet__title">Корзина</h2>
          <button className="cart-sheet__close" onClick={closeCart} aria-label="Закрыть">
            <svg width="16" height="16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <line x1="2" y1="2" x2="14" y2="14" />
              <line x1="14" y1="2" x2="2" y2="14" />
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
                  <img
                    src={item.perfume.image_url}
                    alt={item.perfume.name}
                    className="cart-item__img"
                  />
                ) : (
                  <div className="cart-item__img-placeholder"><BottleIcon size={36} /></div>
                )}

                <div className="cart-item__info">
                  <p className="cart-item__brand">{item.perfume.brand}</p>
                  <p className="cart-item__name">{item.perfume.name}</p>
                  <p className="cart-item__price">
                    {(item.perfume.price * item.quantity).toLocaleString('ru-RU')} ₽
                  </p>
                </div>

                <div className="cart-item__qty">
                  <button
                    className="cart-item__qty-btn"
                    onClick={() => {
                      if (item.quantity <= 1) {
                        void remove(item.perfume.id)
                      } else {
                        void decrement(item.perfume.id)
                      }
                    }}
                    aria-label="Уменьшить"
                  >
                    {item.quantity <= 1 ? '✕' : '−'}
                  </button>
                  <span className="cart-item__qty-num">{item.quantity}</span>
                  <button
                    className="cart-item__qty-btn"
                    onClick={() => void increment(item.perfume.id)}
                    aria-label="Увеличить"
                  >
                    +
                  </button>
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
            <button className="btn btn--primary btn--full">
              Оформить заказ
            </button>
          </div>
        )}
      </div>
    </>
  )
}
