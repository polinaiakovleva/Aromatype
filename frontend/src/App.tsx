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
//
// An explicit marker in the CURRENT url always wins and is re-persisted —
// that's how a user can go from survey mode to shop mode (or back) in the
// same Telegram session. Stored value is only a fallback for when the url
// has no marker at all (the reload-lost-it case above).
//
// localStorage, not sessionStorage: AuthContext.tsx already established this
// precedent for the same reason (JWT/user needs to survive whatever Telegram's
// WebView does between navigations — sessionStorage does not reliably).
const STORAGE_KEY = 'app_mode'

function resolveMode(): 'shop' | 'tma' {
  const params = new URLSearchParams(window.location.search)
  const hasMarker = params.has('tg_init_data') || params.has('mode')

  let mode: 'shop' | 'tma'
  if (hasMarker) {
    const isShopMode = params.has('tg_init_data') || params.get('mode') === 'shop'
    const isTMA = Boolean(window.Telegram?.WebApp?.initData) && !isShopMode
    mode = isTMA ? 'tma' : 'shop'
  } else {
    const stored = localStorage.getItem(STORAGE_KEY)
    if (stored === 'shop' || stored === 'tma') {
      mode = stored
    } else {
      mode = window.Telegram?.WebApp?.initData ? 'tma' : 'shop'
    }
  }

  localStorage.setItem(STORAGE_KEY, mode)
  return mode
}

const mode = resolveMode()

// TEMPORARY DEBUG OVERLAY — remove once the real-Telegram-WebView mode-flip
// bug is diagnosed. Shows on every screen since real Telegram has no console.
function ModeDebugOverlay() {
  let storedValue = 'ERR'
  try {
    storedValue = localStorage.getItem(STORAGE_KEY) ?? 'null'
  } catch (e) {
    storedValue = `THROW:${e instanceof Error ? e.message : String(e)}`
  }
  const hasInitData = Boolean(window.Telegram?.WebApp?.initData)
  const path = window.location.pathname + window.location.search

  return (
    <div
      style={{
        position: 'fixed',
        top: 0,
        left: 0,
        right: 0,
        zIndex: 999999,
        background: 'rgba(0,0,0,0.85)',
        color: '#0f0',
        fontSize: 10,
        fontFamily: 'monospace',
        padding: '4px 6px',
        pointerEvents: 'none',
        wordBreak: 'break-all',
      }}
    >
      mode={mode} | localStorage.app_mode={storedValue} | initData={String(hasInitData)} | path={path}
    </div>
  )
}

export default function App() {
  return (
    <>
      <ModeDebugOverlay />
      {mode === 'tma' ? <TMAApp /> : <WebApp />}
    </>
  )
}
