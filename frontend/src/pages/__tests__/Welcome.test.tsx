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

  it('renders start button', () => {
    render(<MemoryRouter><Welcome /></MemoryRouter>)
    expect(screen.getByText('Начать подбор')).toBeInTheDocument()
  })

  it('navigates to /survey on button click', async () => {
    render(<MemoryRouter><Welcome /></MemoryRouter>)
    await userEvent.click(screen.getByText('Начать подбор'))
    expect(mockNavigate).toHaveBeenCalledWith('/survey')
  })
})
