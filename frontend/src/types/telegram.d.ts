// Минимальные типы для Telegram WebApp API.
// Покрывают только то, что используется в проекте.
// Когда перейдём на @telegram-apps/sdk — этот файл удалим.

interface TelegramButton {
  setText(text: string): void
  show(): void
  hide(): void
  onClick(callback: () => void): void
  offClick(callback: () => void): void
}

interface TelegramWebApp {
  ready(): void
  expand(): void
  disableVerticalSwipes?(): void
  setHeaderColor(color: 'bg_color' | 'secondary_bg_color' | `#${string}`): void
  setBackgroundColor(color: `#${string}`): void
  openLink(url: string, options?: { try_instant_view?: boolean }): void
  close(): void
  platform: string
  version: string
  isVersionAtLeast?(version: string): boolean
  initData: string
  initDataUnsafe: Record<string, unknown>
  MainButton: TelegramButton
  BackButton: TelegramButton
  themeParams: Record<string, string>
}

interface Window {
  Telegram?: {
    WebApp: TelegramWebApp
  }
}
