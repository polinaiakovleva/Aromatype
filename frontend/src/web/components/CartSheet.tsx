import { useEffect, useRef, useState } from 'react'
import type { PointerEvent } from 'react'
import { useCart } from '../context/CartContext'
import { Loader } from './Loader'
import { BottleIcon, BagIcon } from './icons'

const COLLAPSED_RATIO = 0.85

function collapsedHeight(): number {
  return window.innerHeight * COLLAPSED_RATIO
}

function expandedHeight(): number {
  return window.innerHeight
}

export function CartSheet() {
  const { open, closeCart, items, total, loading, increment, decrement, remove } = useCart()
  const [expanded, setExpanded] = useState(false)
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
    }
    return () => { document.body.style.overflow = '' }
  }, [open])

  // Keep the sheet's actual height in sync with collapsed/expanded state
  // whenever we're not in the middle of a drag (drag drives height itself).
  useEffect(() => {
    if (!open || !sheetRef.current || isDragging.current) return
    sheetRef.current.style.height = `${expanded ? expandedHeight() : collapsedHeight()}px`
  }, [open, expanded])

  // Pointer Events cover touch, mouse and pen with one set of handlers, so
  // dragging the handle works the same way on desktop (mouse) and mobile (touch).
  function onPointerDown(e: PointerEvent) {
    if (!sheetRef.current) return
    isDragging.current = true
    dragStartY.current = e.clientY
    dragStartHeight.current = sheetRef.current.getBoundingClientRect().height
    dragDeltaY.current = 0
    e.currentTarget.setPointerCapture(e.pointerId)
    // Disable the sheet's transition while dragging so the height we set
    // below tracks the pointer immediately instead of easing toward it.
    sheetRef.current.style.transition = 'none'
  }

  function onPointerMove(e: PointerEvent) {
    if (!isDragging.current || !sheetRef.current) return
    dragDeltaY.current = e.clientY - dragStartY.current
    // Dragging up (negative delta) grows the sheet toward full height;
    // dragging down shrinks it toward zero — the panel resizes live instead
    // of sliding off as a fixed block.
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

  if (!open) return null

  return (
    <>
      <div className="cart-overlay" onClick={closeCart} />
      <div
        ref={sheetRef}
        className="cart-sheet"
        role="dialog"
        aria-label="Корзина"
      >
        <div
          className="cart-sheet__handle"
          onPointerDown={onPointerDown}
          onPointerMove={onPointerMove}
          onPointerUp={onPointerUp}
          onPointerCancel={onPointerUp}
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
