import { TMAApp } from './tma/App'
import { WebApp } from './web/App'

// Show WebApp (shop) when:
//   ?tg_init_data=...  — user navigated from within TMA (passes initData in URL)
//   ?mode=shop         — bot "Go to shop" WebApp button opened this URL directly
const params = new URLSearchParams(window.location.search)
const isShopMode = params.has('tg_init_data') || params.get('mode') === 'shop'
const isTMA = Boolean(window.Telegram?.WebApp?.initData) && !isShopMode

export default function App() {
  return isTMA ? <TMAApp /> : <WebApp />
}
