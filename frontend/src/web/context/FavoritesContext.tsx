import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
import { getFavorites, addFavorite, removeFavorite } from '../../api/favorites'
import { useAuth } from './AuthContext'
import type { Perfume } from '../../types/api'

interface FavoritesContextValue {
  favIds: Set<number>
  favItems: Perfume[]
  loading: boolean
  toggle: (id: number) => Promise<void>
}

const FavoritesContext = createContext<FavoritesContextValue | null>(null)

export function FavoritesProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const [favItems, setFavItems] = useState<Perfume[]>([])
  const [loading, setLoading] = useState(false)

  const favIds = new Set(favItems.map((p) => p.id))

  useEffect(() => {
    if (!user) { setFavItems([]); return }
    setLoading(true)
    getFavorites()
      .then(setFavItems)
      .catch(() => setFavItems([]))
      .finally(() => setLoading(false))
  }, [user])

  const toggle = useCallback(async (id: number) => {
    const isFav = favItems.some((p) => p.id === id)
    if (isFav) {
      setFavItems((prev) => prev.filter((p) => p.id !== id))
      try {
        await removeFavorite(id)
      } catch {
        getFavorites().then(setFavItems).catch(() => undefined)
      }
    } else {
      try {
        await addFavorite(id)
        const updated = await getFavorites()
        setFavItems(updated)
      } catch {
        //
      }
    }
  }, [favItems])

  return (
    <FavoritesContext.Provider value={{ favIds, favItems, loading, toggle }}>
      {children}
    </FavoritesContext.Provider>
  )
}

export function useFavorites() {
  const ctx = useContext(FavoritesContext)
  if (!ctx) throw new Error('useFavorites must be used inside FavoritesProvider')
  return ctx
}
