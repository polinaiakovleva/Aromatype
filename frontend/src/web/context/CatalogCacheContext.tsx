import { createContext, useContext, useRef, type ReactNode } from 'react'
import type { Perfume } from '../../types/api'

export interface CatalogCache {
  perfumes: Perfume[]
  total: number
  scrollTop: number
  /** True once at least one successful fetch has populated this cache. */
  loaded: boolean
}

function emptyCache(): CatalogCache {
  return { perfumes: [], total: 0, scrollTop: 0, loaded: false }
}

// A plain mutable ref, not React state: Catalog.tsx reads/writes it directly
// (including on every scroll event) without needing this provider itself to
// re-render. It lives above the router's <Routes> (see web/App.tsx) so
// navigating to /perfume/:id and back does not reset it — React Router fully
// unmounts/remounts the Catalog route element on every visit, which used to
// mean starting over from an empty list, offset 0, and scrollTop 0 every time
// the user came back from a product page.
const CatalogCacheContext = createContext<{ current: CatalogCache } | null>(null)

export function CatalogCacheProvider({ children }: { children: ReactNode }) {
  const cacheRef = useRef<CatalogCache>(emptyCache())
  return (
    <CatalogCacheContext.Provider value={cacheRef}>
      {children}
    </CatalogCacheContext.Provider>
  )
}

export function useCatalogCache() {
  const ctx = useContext(CatalogCacheContext)
  if (!ctx) throw new Error('useCatalogCache must be used inside CatalogCacheProvider')
  return ctx
}
