import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { Loader } from '../Loader'

describe('Loader (web)', () => {
  it('renders without text', () => {
    const { container } = render(<Loader />)
    expect(container.querySelector('.loader-spinner')).toBeInTheDocument()
    expect(container.querySelector('.loader-text')).not.toBeInTheDocument()
  })

  it('renders with text', () => {
    render(<Loader text="Загрузка..." />)
    expect(screen.getByText('Загрузка...')).toBeInTheDocument()
  })
})
