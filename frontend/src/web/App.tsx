import './styles.css'
import { Routes, Route, Navigate } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { CartProvider } from './context/CartContext'
import { Header } from './components/Header'
import { BottomNav } from './components/BottomNav'
import { CartSheet } from './components/CartSheet'
import { Home } from './pages/Home'
import { Catalog } from './pages/Catalog'
import { Favorites } from './pages/Favorites'
import { Profile } from './pages/Profile'
import { PerfumeDetail } from './pages/PerfumeDetail'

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
      <CartProvider>
        <Layout />
      </CartProvider>
    </AuthProvider>
  )
}
