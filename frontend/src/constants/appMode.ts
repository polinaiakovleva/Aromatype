// Shared with App.tsx's resolveMode() (TMA vs shop tree selection) and any
// shared page (like AromaTypeResult.tsx) that needs to know which auth scheme
// is actually active for this session — the one thing that ISN'T a reliable
// signal for this is window.Telegram.WebApp.initData, since Telegram injects
// it for the whole Mini App session regardless of which tree/mode is active.
export const APP_MODE_STORAGE_KEY = 'app_mode'

export function isTMAMode(): boolean {
  return localStorage.getItem(APP_MODE_STORAGE_KEY) === 'tma'
}
