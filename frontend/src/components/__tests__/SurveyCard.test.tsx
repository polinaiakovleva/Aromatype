import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import SurveyCard from '../SurveyCard'

const OPTIONS = ['Женский', 'Мужской', 'Не важно']
const QUESTION = 'Укажи свой пол'

describe('SurveyCard', () => {
  it('renders the question', () => {
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={null}
        onSelect={vi.fn()}
      />,
    )
    expect(screen.getByText(QUESTION)).toBeInTheDocument()
  })

  it('renders all options', () => {
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={null}
        onSelect={vi.fn()}
      />,
    )
    OPTIONS.forEach((opt) => {
      expect(screen.getByText(opt)).toBeInTheDocument()
    })
  })

  it('calls onSelect with the clicked option', async () => {
    const onSelect = vi.fn()
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={null}
        onSelect={onSelect}
      />,
    )
    await userEvent.click(screen.getByText('Женский'))
    expect(onSelect).toHaveBeenCalledWith('Женский')
    expect(onSelect).toHaveBeenCalledTimes(1)
  })

  it('marks selected option in single mode', () => {
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected="Мужской"
        onSelect={vi.fn()}
      />,
    )
    expect(screen.getByText('Мужской').closest('button')).toHaveClass('option-selected')
    expect(screen.getByText('Женский').closest('button')).not.toHaveClass('option-selected')
  })

  it('does not show confirm button in single mode', () => {
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={null}
        onSelect={vi.fn()}
      />,
    )
    expect(screen.queryByText('Готово')).not.toBeInTheDocument()
  })

  it('shows disabled confirm button in multi mode when nothing selected', () => {
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={[]}
        multi
        onSelect={vi.fn()}
        onConfirm={vi.fn()}
      />,
    )
    const btn = screen.getByText('Готово')
    expect(btn).toBeInTheDocument()
    expect(btn).toBeDisabled()
  })

  it('enables confirm button in multi mode when options selected', () => {
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={['Женский']}
        multi
        onSelect={vi.fn()}
        onConfirm={vi.fn()}
      />,
    )
    expect(screen.getByText('Готово')).not.toBeDisabled()
  })

  it('calls onConfirm when confirm button clicked', async () => {
    const onConfirm = vi.fn()
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={['Женский']}
        multi
        onSelect={vi.fn()}
        onConfirm={onConfirm}
      />,
    )
    await userEvent.click(screen.getByText('Готово'))
    expect(onConfirm).toHaveBeenCalledTimes(1)
  })

  it('marks multiple selected options in multi mode', () => {
    render(
      <SurveyCard
        question={QUESTION}
        options={OPTIONS}
        selected={['Женский', 'Не важно']}
        multi
        onSelect={vi.fn()}
        onConfirm={vi.fn()}
      />,
    )
    expect(screen.getByText('Женский').closest('button')).toHaveClass('option-selected')
    expect(screen.getByText('Не важно').closest('button')).toHaveClass('option-selected')
    expect(screen.getByText('Мужской').closest('button')).not.toHaveClass('option-selected')
  })
})
