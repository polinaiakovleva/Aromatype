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
    Object.defineProperty(window, 'Telegram', { value: undefined, writable: true, configurable: true })
  })

  it('renders immediately from location.state without fetching', async () => {
    const { getAromaType, getWebAromaType } = await import('../../api/aromaType')
    renderPage({ result: { type: 'reactor', explanation: 'Ты реактор', families: ['citrus'] } })

    expect(await screen.findByText('Ты реактор')).toBeInTheDocument()
    expect(getAromaType).not.toHaveBeenCalled()
    expect(getWebAromaType).not.toHaveBeenCalled()
  })

  it('falls back to fetching the persisted result when state is missing (no Telegram initData)', async () => {
    const { getWebAromaType, getAromaType } = await import('../../api/aromaType')
    vi.mocked(getWebAromaType).mockResolvedValue(mockResult)

    renderPage(undefined)

    await waitFor(() => expect(screen.getByText('Ты усилитель')).toBeInTheDocument())
    expect(getWebAromaType).toHaveBeenCalledTimes(1)
    expect(getAromaType).not.toHaveBeenCalled()
  })

  it('uses the TMA endpoint when Telegram initData is present', async () => {
    const { getAromaType, getWebAromaType } = await import('../../api/aromaType')
    vi.mocked(getAromaType).mockResolvedValue(mockResult)
    ;(window as unknown as { Telegram: unknown }).Telegram = { WebApp: { initData: 'real-init-data' } }

    renderPage(undefined)

    await waitFor(() => expect(screen.getByText('Ты усилитель')).toBeInTheDocument())
    expect(getAromaType).toHaveBeenCalledTimes(1)
    expect(getWebAromaType).not.toHaveBeenCalled()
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
