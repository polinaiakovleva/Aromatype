import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import Welcome from '../Welcome'

const mockNavigate = vi.fn()
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom')
  return { ...actual, useNavigate: () => mockNavigate }
})

describe('Welcome', () => {
  it('renders title', () => {
    render(<MemoryRouter><Welcome /></MemoryRouter>)
    expect(screen.getByText('AromaType')).toBeInTheDocument()
  })

  it('renders aroma type survey button', () => {
    render(<MemoryRouter><Welcome /></MemoryRouter>)
    expect(screen.getByText('Пройти опрос на аромотип')).toBeInTheDocument()
  })

  it('navigates to /aroma-type-survey on button click', async () => {
    render(<MemoryRouter><Welcome /></MemoryRouter>)
    await userEvent.click(screen.getByText('Пройти опрос на аромотип'))
    expect(mockNavigate).toHaveBeenCalledWith('/aroma-type-survey')
  })
})
