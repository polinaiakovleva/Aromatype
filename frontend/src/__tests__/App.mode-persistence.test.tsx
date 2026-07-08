import { describe, it, expect, beforeEach, vi } from 'vitest'
import { render } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'

// Reproduces the exact bug: Telegram WebView reloads mid-session on a route
// that has lost its ?mode=shop marker, while window.Telegram.WebApp.initData
// stays truthy for the whole Mini App session. Without persistence, App.tsx
// would recompute isTMA=true and render TMAApp, whose routes don't include
// /orders — landing on TMAApp's wildcard fallback (or, before that existed,
// a blank screen).

vi.mock('../web/App', () => ({ WebApp: () => <div data-testid="web-app">WebApp rendered</div> }))
vi.mock('../tma/App', () => ({ TMAApp: () => <div data-testid="tma-app">TMAApp rendered</div> }))

describe('App mode persistence across reload', () => {
  beforeEach(() => {
    vi.resetModules()
    localStorage.clear()
    Object.defineProperty(window, 'Telegram', { value: undefined, writable: true, configurable: true })
    window.history.replaceState({}, '', '/')
  })

  it('picks WebApp on first load via ?mode=shop, with Telegram initData present', async () => {
    window.history.replaceState({}, '', '/?mode=shop')
    ;(window as unknown as { Telegram: unknown }).Telegram = { WebApp: { initData: 'real-init-data' } }

    const { default: App } = await import('../App')
    const { getByTestId } = render(<MemoryRouter><App /></MemoryRouter>)
    expect(getByTestId('web-app')).toBeInTheDocument()
  })

  it('stays on WebApp after a simulated reload that lost ?mode=shop (the bug scenario)', async () => {
    // First load: shop mode picked and persisted.
    window.history.replaceState({}, '', '/?mode=shop')
    ;(window as unknown as { Telegram: unknown }).Telegram = { WebApp: { initData: 'real-init-data' } }
    const { default: App1 } = await import('../App')
    const { unmount } = render(<MemoryRouter><App1 /></MemoryRouter>)
    unmount()

    // Simulate Telegram's WebView reloading on /orders — marker is gone from
    // the URL, but Telegram.WebApp.initData is still truthy (same session).
    vi.resetModules()
    window.history.replaceState({}, '', '/orders')

    const { default: App2 } = await import('../App')
    const { getByTestId } = render(<MemoryRouter><App2 /></MemoryRouter>)
    // Must still be WebApp — persisted storage should have pinned the decision.
    expect(getByTestId('web-app')).toBeInTheDocument()
  })

  it('picks TMAApp when opened directly inside Telegram with no shop marker', async () => {
    window.history.replaceState({}, '', '/aroma-type-survey')
    ;(window as unknown as { Telegram: unknown }).Telegram = { WebApp: { initData: 'real-init-data' } }

    const { default: App } = await import('../App')
    const { getByTestId } = render(<MemoryRouter><App /></MemoryRouter>)
    expect(getByTestId('tma-app')).toBeInTheDocument()
  })

  it('an explicit ?mode=shop marker overrides a stale stored "tma" from an earlier survey-mode visit', async () => {
    // Earlier in the same Telegram client: user opened the survey button.
    window.history.replaceState({}, '', '/aroma-type-survey')
    ;(window as unknown as { Telegram: unknown }).Telegram = { WebApp: { initData: 'real-init-data' } }
    const { default: App1 } = await import('../App')
    const { unmount } = render(<MemoryRouter><App1 /></MemoryRouter>)
    unmount()
    expect(localStorage.getItem('app_mode')).toBe('tma')

    // Now the user taps the bot's "Перейти в магазин" button — explicit
    // ?mode=shop marker must win over the stale stored 'tma'.
    vi.resetModules()
    window.history.replaceState({}, '', '/?mode=shop')

    const { default: App2 } = await import('../App')
    const { getByTestId } = render(<MemoryRouter><App2 /></MemoryRouter>)
    expect(getByTestId('web-app')).toBeInTheDocument()
    expect(localStorage.getItem('app_mode')).toBe('shop')
  })
})
