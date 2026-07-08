import {
  createContext, useContext, useState, useCallback, useEffect, type ReactNode,
} from 'react'
import type { CartItem } from '../../types/api'
import {
  getCart, addToCart, incrementCart, decrementCart, removeFromCart,
} from '../../api/cart'
import { useAuth } from './AuthContext'

interface CartContextValue {
  items: CartItem[]
  itemCount: number
  total: number
  open: boolean
  loading: boolean
  openCart: () => void
  closeCart: () => void
  fetchCart: () => Promise<void>
  add: (perfumeId: number) => Promise<void>
  increment: (perfumeId: number) => Promise<void>
  decrement: (perfumeId: number) => Promise<void>
  remove: (perfumeId: number) => Promise<void>
  clear: () => Promise<void>
}

const CartContext = createContext<CartContextValue | null>(null)

export function CartProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const [items, setItems] = useState<CartItem[]>([])
  const [open, setOpen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [pendingCount, setPendingCount] = useState(0)

  const itemCount = items.reduce((s, i) => s + i.quantity, 0) + pendingCount
  const total = items.reduce((s, i) => s + i.perfume.price * i.quantity, 0)

  useEffect(() => {
    if (!user) {
      setItems([])
      setOpen(false)
    }
  }, [user])

  const fetchCart = useCallback(async () => {
    if (!user) return
    setLoading(true)
    try {
      const data = await getCart()
      setItems(data.items ?? [])
    } catch {
      // silently fail — user sees empty cart
    } finally {
      setLoading(false)
    }
  }, [user])

  const openCart = useCallback(() => {
    setOpen(true)
    void fetchCart()
  }, [fetchCart])

  const closeCart = useCallback(() => setOpen(false), [])

  const add = useCallback(async (id: number) => {
    setPendingCount((c) => c + 1)
    try {
      await addToCart(id)
      await fetchCart()
    } finally {
      setPendingCount((c) => c - 1)
    }
  }, [fetchCart])

  const increment = useCallback(async (id: number) => {
    await incrementCart(id)
    await fetchCart()
  }, [fetchCart])

  const decrement = useCallback(async (id: number) => {
    await decrementCart(id)
    await fetchCart()
  }, [fetchCart])

  const remove = useCallback(async (id: number) => {
    await removeFromCart(id)
    await fetchCart()
  }, [fetchCart])

  // No bulk-clear endpoint on the backend — remove every item individually.
  const clear = useCallback(async () => {
    await Promise.all(items.map((item) => removeFromCart(item.perfume.id)))
    await fetchCart()
  }, [items, fetchCart])

  return (
    <CartContext.Provider
      value={{ items, itemCount, total, open, loading, openCart, closeCart, fetchCart, add, increment, decrement, remove, clear }}
    >
      {children}
    </CartContext.Provider>
  )
}

export function useCart() {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart must be used inside CartProvider')
  return ctx
}
