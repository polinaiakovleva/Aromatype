import './styles.css'
import { Routes, Route, Navigate } from 'react-router-dom'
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

function Layout() {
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
