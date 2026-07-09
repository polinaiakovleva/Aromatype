import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Routes, Route } from 'react-router-dom'
import AromaTypeResultPage from '../AromaTypeResult'

// navigate(..., { state }) is purely in-memory and doesn't survive a reload —
// Telegram's WebView has been observed reloading mid-navigation elsewhere in
// this app (see the mock-payment mode-marker bug). These tests cover the
// fallback: when location.state has no result, fetch the already-persisted
// result from the backend instead of showing a dead end.

const mockResult = {
  has_result: true,
  type: 'amplifier' as const,
  explanation: 'Ты усилитель',
  families: ['woody'],
  recommendations: [],
}

vi.mock('../../api/aromaType', () => ({
  getAromaType: vi.fn(),
  getWebAromaType: vi.fn(),
}))

function renderPage(initialState?: unknown) {
  return render(
    <MemoryRouter initialEntries={[{ pathname: '/aroma-type-result', state: initialState }]}>
      <Routes>
        <Route path="/aroma-type-result" element={<AromaTypeResultPage />} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('AromaTypeResultPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    Object.defineProperty(window, 'Telegram', { value: undefined, writable: true, configurable: true })
  })

  it('renders immediately from location.state without fetching', async () => {
    const { getAromaType, getWebAromaType } = await import('../../api/aromaType')
    renderPage({ result: { type: 'reactor', explanation: 'Ты реактор', families: ['citrus'] } })

    expect(await screen.findByText('Ты реактор')).toBeInTheDocument()
    expect(getAromaType).not.toHaveBeenCalled()
    expect(getWebAromaType).not.toHaveBeenCalled()
  })

  it('falls back to the web endpoint when app_mode is "shop", state is missing', async () => {
    const { getWebAromaType, getAromaType } = await import('../../api/aromaType')
    vi.mocked(getWebAromaType).mockResolvedValue(mockResult)
    localStorage.setItem('app_mode', 'shop')

    renderPage(undefined)

    await waitFor(() => expect(screen.getByText('Ты усилитель')).toBeInTheDocument())
    expect(getWebAromaType).toHaveBeenCalledTimes(1)
    expect(getAromaType).not.toHaveBeenCalled()
  })

  it('uses the TMA endpoint when app_mode is "tma"', async () => {
    const { getAromaType, getWebAromaType } = await import('../../api/aromaType')
    vi.mocked(getAromaType).mockResolvedValue(mockResult)
    localStorage.setItem('app_mode', 'tma')

    renderPage(undefined)

    await waitFor(() => expect(screen.getByText('Ты усилитель')).toBeInTheDocument())
    expect(getAromaType).toHaveBeenCalledTimes(1)
    expect(getWebAromaType).not.toHaveBeenCalled()
  })

  // Regression: window.Telegram.WebApp.initData is truthy for the WHOLE Mini
  // App session regardless of shop/tma mode (Telegram injects it unconditionally).
  // Using it to pick the endpoint — instead of the already-resolved app_mode —
  // sent shop-mode users to the TMA-only endpoint, which could hang out a very
  // long client timeout instead of failing fast, presenting as infinite loading.
  it('uses the WEB endpoint for a shop-mode session even though Telegram initData is present', async () => {
    const { getAromaType, getWebAromaType } = await import('../../api/aromaType')
    vi.mocked(getWebAromaType).mockResolvedValue(mockResult)
    localStorage.setItem('app_mode', 'shop')
    ;(window as unknown as { Telegram: unknown }).Telegram = { WebApp: { initData: 'real-init-data' } }

    renderPage(undefined)

    await waitFor(() => expect(screen.getByText('Ты усилитель')).toBeInTheDocument())
    expect(getWebAromaType).toHaveBeenCalledTimes(1)
    expect(getAromaType).not.toHaveBeenCalled()
  })

  it('shows the "no data" fallback only after the fetch resolves with no result', async () => {
    const { getWebAromaType } = await import('../../api/aromaType')
    vi.mocked(getWebAromaType).mockResolvedValue({ has_result: false })

    renderPage(undefined)

    // Loading spinner first, not the dead-end fallback prematurely.
    expect(screen.queryByText('На главную')).not.toBeInTheDocument()

    await waitFor(() => expect(screen.getByText('На главную')).toBeInTheDocument())
    expect(screen.getByText('Нет данных. Пройди опрос сначала.')).toBeInTheDocument()
  })
})
