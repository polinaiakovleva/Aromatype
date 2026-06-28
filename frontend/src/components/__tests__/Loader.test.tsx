import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import Loader from '../Loader'

describe('Loader', () => {
  it('renders loader wrapper', () => {
    render(<Loader />)
    expect(screen.getByLabelText('Загрузка')).toBeInTheDocument()
  })

  it('renders spinner element', () => {
    const { container } = render(<Loader />)
    expect(container.querySelector('.loader-spinner')).toBeInTheDocument()
  })
})
