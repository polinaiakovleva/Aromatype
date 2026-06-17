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
