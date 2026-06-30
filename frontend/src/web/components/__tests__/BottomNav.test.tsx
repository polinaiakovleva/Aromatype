import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { BottomNav } from '../BottomNav'

const mockNavigate = vi.fn()
const mockOpenCart = vi.fn()

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return {
    ...actual,
    useNavigate: () => mockNavigate,
    useLocation: () => ({ pathname: '/' }),
  }
})

vi.mock('../../context/CartContext', () => ({
  useCart: () => ({ openCart: mockOpenCart, itemCount: 0 }),
}))

function renderNav() {
  return render(
    <MemoryRouter>
      <BottomNav />
    </MemoryRouter>,
  )
}

describe('BottomNav', () => {
  beforeEach(() => vi.clearAllMocks())

  it('renders all four tabs', () => {
    renderNav()
    expect(screen.getByText('Главная')).toBeInTheDocument()
    expect(screen.getByText('Каталог')).toBeInTheDocument()
    expect(screen.getByText('Корзина')).toBeInTheDocument()
    expect(screen.getByText('Профиль')).toBeInTheDocument()
  })

  it('marks home tab as active on / path', () => {
    renderNav()
    expect(screen.getByLabelText('Главная')).toHaveAttribute('aria-current', 'page')
  })

  it('navigates to catalog on tab click', async () => {
    renderNav()
    await userEvent.click(screen.getByLabelText('Каталог'))
    expect(mockNavigate).toHaveBeenCalledWith('/catalog')
  })

  it('opens cart sheet on cart tab click', async () => {
    renderNav()
    await userEvent.click(screen.getByLabelText('Корзина'))
    expect(mockOpenCart).toHaveBeenCalled()
  })

  it('navigates to profile on tab click', async () => {
    renderNav()
    await userEvent.click(screen.getByLabelText('Профиль'))
    expect(mockNavigate).toHaveBeenCalledWith('/profile')
  })
})
