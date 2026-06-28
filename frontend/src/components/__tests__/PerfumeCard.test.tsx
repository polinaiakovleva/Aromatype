import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import PerfumeCard from '../PerfumeCard'
import type { Recommendation } from '../../types/api'

const mockRecommendation: Recommendation = {
  perfume: {
    id: 1,
    name: 'Chanel No. 5',
    brand: 'Chanel',
    image_url: '',
    description: 'Iconic fragrance',
    gender: 'женский',
    price: 15000,
    accords: ['floral', 'powdery'],
    notes_top: ['Aldehydes', 'Neroli'],
    notes_middle: ['Rose', 'Jasmine'],
    notes_base: ['Sandalwood', 'Musk'],
  },
  reason: 'Идеально подходит для романтического вечера',
}

describe('PerfumeCard', () => {
  let navigatedTo = ''

  beforeEach(() => {
    vi.clearAllMocks()
    navigatedTo = ''
    Object.defineProperty(window, 'location', {
      value: { ...window.location, origin: 'http://localhost', set href(url: string) { navigatedTo = url } },
      writable: true,
      configurable: true,
    })
  })

  it('renders perfume name', () => {
    render(<PerfumeCard recommendation={mockRecommendation} />)
    expect(screen.getByText('Chanel No. 5')).toBeInTheDocument()
  })

  it('renders perfume brand', () => {
    render(<PerfumeCard recommendation={mockRecommendation} />)
    expect(screen.getByText('Chanel')).toBeInTheDocument()
  })

  it('renders the recommendation reason', () => {
    render(<PerfumeCard recommendation={mockRecommendation} />)
    expect(
      screen.getByText('Идеально подходит для романтического вечера'),
    ).toBeInTheDocument()
  })

  it('renders all notes (top + middle + base)', () => {
    render(<PerfumeCard recommendation={mockRecommendation} />)
    const allNotes = [
      ...mockRecommendation.perfume.notes_top,
      ...mockRecommendation.perfume.notes_middle,
      ...mockRecommendation.perfume.notes_base,
    ]
    allNotes.forEach((note) => {
      expect(screen.getByText(note)).toBeInTheDocument()
    })
  })

  it('renders buy button', () => {
    render(<PerfumeCard recommendation={mockRecommendation} />)
    expect(screen.getByText('Смотреть в магазине')).toBeInTheDocument()
  })

  it('navigates to perfume page in same window when buy button clicked', async () => {
    render(<PerfumeCard recommendation={mockRecommendation} />)
    await userEvent.click(screen.getByText('Смотреть в магазине'))
    expect(navigatedTo).toContain('/perfume/1')
  })

  it('renders notes as separate elements', () => {
    render(<PerfumeCard recommendation={mockRecommendation} />)
    const noteElements = document.querySelectorAll('.note')
    expect(noteElements).toHaveLength(6)
  })
})
