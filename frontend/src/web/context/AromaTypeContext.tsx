import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
import { getWebAromaType } from '../../api/aromaType'
import { AROMA_TYPE_UPDATED_EVENT } from '../../constants/events'
import { useAuth } from './AuthContext'
import type { AromaTypeResponse } from '../../types/api'

interface AromaTypeContextValue {
  aromaType: AromaTypeResponse | null
  /** True only while the first fetch for the current user is in flight — used to
   *  render a neutral skeleton instead of flashing generic content that then
   *  flips to personalized (or vice versa). */
  loading: boolean
}

const AromaTypeContext = createContext<AromaTypeContextValue | null>(null)

export function AromaTypeProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const [aromaType, setAromaType] = useState<AromaTypeResponse | null>(null)
  // Initialized from `user` (already hydrated synchronously from localStorage by
  // AuthProvider) so a logged-in user's first render knows a fetch is coming —
  // this is what lets Home/Catalog/Profile show a skeleton instead of the
  // generic ("no aroma type") state that would otherwise flash before the real
  // result arrives.
  const [loading, setLoading] = useState(() => Boolean(user))

  const fetchAromaType = useCallback(() => {
    if (!user) {
      setAromaType(null)
      setLoading(false)
      return
    }
    setLoading(true)
    getWebAromaType()
      .then(setAromaType)
      .catch(() => setAromaType({ has_result: false }))
      .finally(() => setLoading(false))
  }, [user])

  // Fetched once per login (cached in this provider for the whole session —
  // switching tabs/pages re-mounts consumers but not this provider, so no
  // redundant re-fetch happens).
  useEffect(() => {
    fetchAromaType()
  }, [fetchAromaType])

  useEffect(() => {
    window.addEventListener(AROMA_TYPE_UPDATED_EVENT, fetchAromaType)
    return () => window.removeEventListener(AROMA_TYPE_UPDATED_EVENT, fetchAromaType)
  }, [fetchAromaType])

  return (
    <AromaTypeContext.Provider value={{ aromaType, loading }}>
      {children}
    </AromaTypeContext.Provider>
  )
}

export function useAromaType() {
  const ctx = useContext(AromaTypeContext)
  if (!ctx) throw new Error('useAromaType must be used inside AromaTypeProvider')
  return ctx
}
