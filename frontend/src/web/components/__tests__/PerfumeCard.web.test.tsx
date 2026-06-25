import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { PerfumeCard } from '../PerfumeCard'
import type { Perfume } from '../../../types/api'

const mockNavigate = vi.fn()
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return { ...actual, useNavigate: () => mockNavigate }
})

const mockPerfume: Perfume = {
  id: 42,
  name: 'Sauvage',
  brand: 'Dior',
  image_url: '',
  description: 'Fresh and raw',
  gender: 'мужской',
  price: 12000,
  accords: ['woody', 'fresh'],
  notes_top: ['Bergamot'],
  notes_middle: ['Pepper'],
  notes_base: ['Ambroxan'],
}

function renderCard(props: Partial<Parameters<typeof PerfumeCard>[0]> = {}) {
  return render(
    <MemoryRouter>
      <PerfumeCard perfume={mockPerfume} index={0} {...props} />
    </MemoryRouter>,
  )
}

describe('Web PerfumeCard', () => {
  beforeEach(() => vi.clearAllMocks())

  it('renders brand and name', () => {
    renderCard()
    expect(screen.getByText('Dior')).toBeInTheDocument()
    expect(screen.getByText('Sauvage')).toBeInTheDocument()
  })

  it('renders formatted price', () => {
    renderCard()
    expect(screen.getByText(/12\s*000\s*₽/)).toBeInTheDocument()
  })

  it('navigates to perfume detail on click', async () => {
    renderCard()
    await userEvent.click(screen.getByRole('button', { name: /sauvage|dior/i }))
    expect(mockNavigate).toHaveBeenCalledWith('/perfume/42')
  })

  it('applies alt class for odd index', () => {
    const { container } = renderCard({ index: 1 })
    expect(container.querySelector('.perfume-card--alt')).not.toBeNull()
  })

  it('does not apply alt class for even index', () => {
    const { container } = renderCard({ index: 0 })
    expect(container.querySelector('.perfume-card--alt')).toBeNull()
  })

  it('shows placeholder when no image_url', () => {
    renderCard()
    // No img element when image_url is empty
    expect(screen.queryByRole('img')).toBeNull()
  })

  it('shows img when image_url provided', () => {
    renderCard({ perfume: { ...mockPerfume, image_url: 'https://example.com/img.jpg' } })
    expect(screen.getByRole('img')).toBeInTheDocument()
  })

  it('does not show fav button when onFavToggle not provided', () => {
    renderCard()
    expect(screen.queryByLabelText(/избранн/i)).toBeNull()
  })

  it('shows fav button when onFavToggle provided', () => {
    renderCard({ onFavToggle: vi.fn() })
    expect(screen.getByLabelText(/избранн/i)).toBeInTheDocument()
  })

  it('calls onFavToggle with perfume id on fav click', async () => {
    const onFavToggle = vi.fn()
    renderCard({ onFavToggle })
    await userEvent.click(screen.getByLabelText(/избранн/i))
    expect(onFavToggle).toHaveBeenCalledWith(42)
  })

  it('fav button has active class when isFav=true', () => {
    renderCard({ onFavToggle: vi.fn(), isFav: true })
    expect(screen.getByLabelText(/убрать из избранного/i)).toBeInTheDocument()
  })

  it('fav click does not trigger card navigation', async () => {
    const onFavToggle = vi.fn()
    renderCard({ onFavToggle })
    await userEvent.click(screen.getByLabelText(/избранн/i))
    // navigate should NOT be called — stopPropagation prevents it
    expect(mockNavigate).not.toHaveBeenCalled()
  })
})
