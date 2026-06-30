import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { Header } from '../Header'

const mockNavigate = vi.fn()
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return { ...actual, useNavigate: () => mockNavigate }
})

function renderHeader() {
  return render(
    <MemoryRouter>
      <Header />
    </MemoryRouter>,
  )
}

describe('Header', () => {
  beforeEach(() => vi.clearAllMocks())

  it('renders logo text', () => {
    renderHeader()
    expect(screen.getByText('AromaType')).toBeInTheDocument()
  })

  it('navigates to catalog on search click', async () => {
    renderHeader()
    await userEvent.click(screen.getByLabelText('Каталог'))
    expect(mockNavigate).toHaveBeenCalledWith('/catalog')
  })

  it('navigates to home on logo click', async () => {
    renderHeader()
    await userEvent.click(screen.getByText('AromaType'))
    expect(mockNavigate).toHaveBeenCalledWith('/')
  })

  it('navigates to favorites on heart click', async () => {
    renderHeader()
    await userEvent.click(screen.getByLabelText('Избранное'))
    expect(mockNavigate).toHaveBeenCalledWith('/favorites')
  })
})
