import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Routes, Route } from 'react-router-dom'
import { useStickyShopModeMarker } from '../App'
import { Checkout } from '../pages/Checkout'
import { Orders } from '../pages/Orders'
import AromaTypeSurvey from '../../pages/AromaTypeSurvey'
import AromaTypeResultPage from '../../pages/AromaTypeResult'

// Full-mechanism regression coverage for the three scenarios that must all
// keep working at once (see web/App.tsx's useStickyShopModeMarker comment):
//   1. survey completion (TMA or shop) -> stay on the result, no hang
//   2. shop checkout -> payment -> stay on orders, no redirect to survey
//   3. sitting on orders, nothing randomly redirects to the result page
//
// These mount the REAL page components through a REAL useStickyShopModeMarker
// (not a mock), because the bug this covers was a race between that effect
// and each page's own navigate(path, { state }) call — a mock would hide it.

vi.mock('../../hooks/useTelegram', () => ({
  useBackButton: vi.fn(),
  openExternalLink: vi.fn(),
}))

vi.mock('../../constants/events', () => ({ AROMA_TYPE_UPDATED_EVENT: 'aroma-type:updated' }))

vi.mock('../../api/aromaType', () => ({
  postAromaTypeSurvey: vi.fn(),
  getAromaType: vi.fn(),
  getWebAromaType: vi.fn(),
}))

vi.mock('../../api/orders', () => ({
  createOrder: vi.fn(),
  getOrders: vi.fn(),
  cancelOrder: vi.fn(),
  payOrder: vi.fn(),
}))

const mockUser = { id: 555, first_name: 'Test', last_name: '', username: '', photo_url: '', auth_date: 0, hash: '' }

vi.mock('../context/AuthContext', () => ({
  useAuth: () => ({ user: mockUser, token: 'x', login: vi.fn(), logout: vi.fn() }),
}))

const cartItems = [{ perfume: { id: 1, name: 'Test', brand: 'B', price: 99 }, quantity: 1 }]
const clearMock = vi.fn().mockResolvedValue(undefined)

vi.mock('../context/CartContext', () => ({
  useCart: () => ({ items: cartItems, total: 99, clear: clearMock }),
}))

function TestLayout() {
  useStickyShopModeMarker()
  return (
    <Routes>
      <Route path="/checkout" element={<Checkout />} />
      <Route path="/orders" element={<Orders />} />
      <Route path="/aroma-type-survey" element={<AromaTypeSurvey />} />
      <Route path="/aroma-type-result" element={<AromaTypeResultPage />} />
    </Routes>
  )
}

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <TestLayout />
    </MemoryRouter>,
  )
}

const surveyClicks = [
  'Мужской', 'Жирная', 'Теплее', 'Да, очень сильно',
  'Да, часто реагирует', 'Рыжий / светлый', 'Худощавое', 'Да',
]

describe('shop-mode routing: survey completion stays on the result screen', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('shows the result immediately after finishing the survey — no permanent spinner', async () => {
    const { postAromaTypeSurvey } = await import('../../api/aromaType')
    vi.mocked(postAromaTypeSurvey).mockResolvedValue({
      type: 'amplifier', explanation: 'Ты усилитель', families: ['woody'], recommendations: [],
    })

    const user = userEvent.setup()
    renderAt('/aroma-type-survey')

    for (const label of surveyClicks) {
      await user.click(await screen.findByText(label))
    }

    // Real result content, not the "Нет данных" dead end and not a stuck spinner.
    expect(await screen.findByText('Ты усилитель')).toBeInTheDocument()
    expect(screen.queryByText('Нет данных. Пройди опрос сначала.')).not.toBeInTheDocument()
  })
})

describe('shop-mode routing: checkout stays on orders, no survey redirect', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('lands on /orders and renders it after placing an order', async () => {
    const { createOrder } = await import('../../api/orders')
    const { getOrders } = await import('../../api/orders')
    vi.mocked(createOrder).mockResolvedValue({ order_id: 1, status: 'pending' })
    vi.mocked(getOrders).mockResolvedValue({ orders: [] })

    const user = userEvent.setup()
    renderAt('/checkout')

    await user.type(screen.getByLabelText(/Телефон/i), '9991234567')
    await user.type(screen.getByLabelText(/Email/i), 'a@b.com')
    await user.type(screen.getByLabelText(/Адрес доставки/i), 'Moscow')
    await user.click(screen.getByRole('button', { name: /Подтвердить заказ/i }))

    await waitFor(() => expect(clearMock).toHaveBeenCalled())
    // Confirms we actually rendered Orders (not bounced to survey/result).
    await waitFor(() => expect(getOrders).toHaveBeenCalled())
  })
})

describe('shop-mode routing: sitting on orders never redirects to the result page', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('stays on orders content across several sticky-marker effect passes', async () => {
    const { getOrders } = await import('../../api/orders')
    vi.mocked(getOrders).mockResolvedValue({ orders: [] })

    renderAt('/orders')

    await waitFor(() => expect(getOrders).toHaveBeenCalled())
    // Give the sticky-marker effect (and any re-renders it causes) time to
    // settle, then confirm we're still looking at Orders, not the survey.
    await new Promise((r) => setTimeout(r, 50))
    expect(screen.queryByText('Ваш пол?')).not.toBeInTheDocument()
  })
})
