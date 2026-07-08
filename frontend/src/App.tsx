import { TMAApp } from './tma/App'
import { WebApp } from './web/App'

// Show WebApp (shop) when:
//   ?tg_init_data=...  — user navigated from within TMA (passes initData in URL)
//   ?mode=shop         — bot "Go to shop" WebApp button opened this URL directly
//
// Telegram's WebView can reload the page mid-session (e.g. after an external
// redirect back from a payment provider, or its own SPA-navigation quirks —
// see openExternalLink() in hooks/useTelegram.ts). A reload re-evaluates this
// module from whatever the current URL is, which by then has usually lost the
// ?mode=shop/?tg_init_data marker (normal client-side navigate() doesn't carry
// query strings along), while window.Telegram.WebApp.initData is still truthy
// for the whole Mini App session regardless of path — so without persistence
// this would flip back to TMAApp, whose routes don't include the shop pages.
// sessionStorage survives reloads of the same WebView tab, so we pin the
// decision made on first load and never re-derive it from a stale URL.
const STORAGE_KEY = 'app_mode'

function resolveMode(): 'shop' | 'tma' {
  const stored = sessionStorage.getItem(STORAGE_KEY)
  if (stored === 'shop' || stored === 'tma') return stored

  const params = new URLSearchParams(window.location.search)
  const isShopMode = params.has('tg_init_data') || params.get('mode') === 'shop'
  const isTMA = Boolean(window.Telegram?.WebApp?.initData) && !isShopMode
  const mode = isTMA ? 'tma' : 'shop'
  sessionStorage.setItem(STORAGE_KEY, mode)
  return mode
}

const mode = resolveMode()

export default function App() {
  return mode === 'tma' ? <TMAApp /> : <WebApp />
}
