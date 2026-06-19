import { useEffect } from 'react'

interface MainButtonOptions {
  text: string
  onClick: () => void
  show?: boolean
}

export function useTelegram(): { tg: TelegramWebApp | null } {
  const tg = typeof window !== 'undefined' ? window.Telegram?.WebApp ?? null : null
  return { tg }
}

export function useMainButton({ text, onClick, show = true }: MainButtonOptions): void {
  useEffect(() => {
    const tg = window.Telegram?.WebApp
    if (!tg) return

    tg.MainButton.setText(text)
    if (show) tg.MainButton.show()
    else      tg.MainButton.hide()
    tg.MainButton.onClick(onClick)

    return () => {
      tg.MainButton.hide()
      tg.MainButton.offClick(onClick)
    }
  }, [text, onClick, show])
}

/**
 * Opens a URL on the website (e.g. a product page) from inside the Mini App.
 * Telegram's webview can't navigate the SPA router to a web-only route, so we
 * always escape to the system browser via Telegram's openLink. Falls back to
 * window.open when running outside Telegram (e.g. local testing).
 */
export function openExternalLink(url: string): void {
  const tg = window.Telegram?.WebApp
  if (tg?.openLink) {
    tg.openLink(url)
  } else {
    window.open(url, '_blank', 'noopener,noreferrer')
  }
}

export function useBackButton(onClick: () => void): void {
  useEffect(() => {
    const tg = window.Telegram?.WebApp
    if (!tg) return

    tg.BackButton.show()
    tg.BackButton.onClick(onClick)

    return () => {
      tg.BackButton.hide()
      tg.BackButton.offClick(onClick)
    }
  }, [onClick])
}
