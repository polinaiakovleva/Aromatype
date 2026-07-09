import './styles.css'
import { useEffect } from 'react'
import { Routes, Route, Navigate, useLocation, useNavigate } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { CartProvider } from './context/CartContext'
import { FavoritesProvider } from './context/FavoritesContext'
import { AromaTypeProvider } from './context/AromaTypeContext'
import { CatalogCacheProvider } from './context/CatalogCacheContext'
import { Header } from './components/Header'
import { BottomNav } from './components/BottomNav'
import { CartSheet } from './components/CartSheet'
import { Home } from './pages/Home'
import { Catalog } from './pages/Catalog'
import { Favorites } from './pages/Favorites'
import { Profile } from './pages/Profile'
import { PerfumeDetail } from './pages/PerfumeDetail'
import { Orders } from './pages/Orders'
import { Checkout } from './pages/Checkout'
import { MockPayment } from './pages/MockPayment'
import AromaTypeSurvey from '../pages/AromaTypeSurvey'
import AromaTypeResultPage from '../pages/AromaTypeResult'

// App.tsx's resolveMode() persists the shop/tma choice in localStorage so it
// survives a reload — but real Telegram WebView navigation has been observed
// to not reliably carry that over (the URL's own ?mode=shop marker gets
// dropped by normal client-side navigate() and localStorage alone wasn't
// enough). Stamping the marker back onto the address bar on every route
// change makes any future reload, by any mechanism, self-heal straight from
// the URL — resolveMode() checks the URL before ever consulting storage.
//
// This fires on every route change, so it must forward the current
// location.state along with its own replace — otherwise it races any other
// navigate(path, { state }) call (AromaTypeSurvey → result, Home/Profile "view
// result" CTAs, Checkout → orders): that navigation mounts the target page
// with state present, then this effect immediately replaces the URL again
// without state, wiping it. That's not hypothetical — it's exactly what was
// producing a stuck "loading forever" screen after finishing the survey.
export function useStickyShopModeMarker() {
  const location = useLocation()
  const navigate = useNavigate()

  useEffect(() => {
    const params = new URLSearchParams(location.search)
    if (params.has('tg_init_data') || params.get('mode') === 'shop') return
    params.set('mode', 'shop')
    navigate(`${location.pathname}?${params.toString()}${location.hash}`, { replace: true, state: location.state })
  }, [location.pathname, location.search, location.hash, navigate])
}

function Layout() {
  useStickyShopModeMarker()
  return (
    <div className="app-shell">
      <Header />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/catalog" element={<Catalog />} />
        <Route path="/favorites" element={<Favorites />} />
        <Route path="/profile" element={<Profile />} />
        <Route path="/perfume/:id" element={<PerfumeDetail />} />
        <Route path="/orders" element={<Orders />} />
        <Route path="/checkout" element={<Checkout />} />
        <Route path="/mock-payment" element={<MockPayment />} />
        <Route path="/aroma-type-survey" element={<AromaTypeSurvey />} />
        <Route path="/aroma-type-result" element={<AromaTypeResultPage />} />
        <Route path="/survey" element={<Navigate to="/" replace />} />
        <Route path="*" element={<Home />} />
      </Routes>
      <BottomNav />
      <CartSheet />
    </div>
  )
}

// No BrowserRouter here — provided by src/main.tsx
export function WebApp() {
  return (
    <AuthProvider>
      <AromaTypeProvider>
        <CatalogCacheProvider>
          <CartProvider>
            <FavoritesProvider>
              <Layout />
            </FavoritesProvider>
          </CartProvider>
        </CatalogCacheProvider>
      </AromaTypeProvider>
    </AuthProvider>
  )
}
