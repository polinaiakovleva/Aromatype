import { TMAApp } from './tma/App'
import { WebApp } from './web/App'

// If URL contains tg_init_data — we navigated from TMA to the web shop
// Show WebApp even though Telegram WebApp object is still present
const isShopMode = new URLSearchParams(window.location.search).has('tg_init_data')
const isTMA = Boolean(window.Telegram?.WebApp?.initData) && !isShopMode

export default function App() {
  return isTMA ? <TMAApp /> : <WebApp />
}
