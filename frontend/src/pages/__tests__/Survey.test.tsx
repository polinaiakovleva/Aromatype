import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import Survey from '../Survey'
import { STEPS } from '../../constants/survey'

// Mock Telegram hooks — no WebApp in test environment
vi.mock('../../hooks/useTelegram', () => ({
  useBackButton: vi.fn(),
  openExternalLink: vi.fn(),
}))

const mockNavigate = vi.fn()
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return { ...actual, useNavigate: () => mockNavigate }
})

function renderSurvey() {
  return render(
    <MemoryRouter>
      <Survey />
    </MemoryRouter>,
  )
}

describe('Survey page', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders the first step question', () => {
    renderSurvey()
    expect(screen.getByText(STEPS[0].question)).toBeInTheDocument()
  })

  it('renders all options for the first step', () => {
    renderSurvey()
    STEPS[0].options.forEach((opt) => {
      expect(screen.getByText(opt)).toBeInTheDocument()
    })
  })

  it('renders progress indicator', () => {
    renderSurvey()
    expect(screen.getByText(`Шаг 1 из ${STEPS.length}`)).toBeInTheDocument()
  })

  it('advances to next step when single option selected', async () => {
    renderSurvey()
    expect(screen.getByText(STEPS[0].question)).toBeInTheDocument()
    await userEvent.click(screen.getByText(STEPS[0].options[0]))
    expect(screen.getByText(STEPS[1].question)).toBeInTheDocument()
    expect(screen.getByText(`Шаг 2 из ${STEPS.length}`)).toBeInTheDocument()
  })

  it('stays on multi-select step after selecting option (no auto-advance)', async () => {
    renderSurvey()
    // Navigate through all single-select steps
    for (let i = 0; i < STEPS.length - 1; i++) {
      if (!STEPS[i].multi) {
        await userEvent.click(screen.getByText(STEPS[i].options[0]))
      }
    }
    const lastStep = STEPS[STEPS.length - 1]
    expect(screen.getByText(lastStep.question)).toBeInTheDocument()

    await userEvent.click(screen.getByText(lastStep.options[0]))
    // Still on the same step
    expect(screen.getByText(lastStep.question)).toBeInTheDocument()
  })

  it('navigates to /loading with answers after completing all steps', async () => {
    renderSurvey()
    for (let i = 0; i < STEPS.length - 1; i++) {
      if (!STEPS[i].multi) {
        await userEvent.click(screen.getByText(STEPS[i].options[0]))
      }
    }
    // Last step is multi — select an option then confirm
    await userEvent.click(screen.getByText(STEPS[STEPS.length - 1].options[0]))
    await userEvent.click(screen.getByText('Готово'))

    expect(mockNavigate).toHaveBeenCalledWith(
      '/loading',
      expect.objectContaining({
        state: expect.objectContaining({ answers: expect.any(Object) }),
      }),
    )
  })

  it('calls useBackButton with a function', async () => {
    const { useBackButton } = await import('../../hooks/useTelegram')
    renderSurvey()
    expect(vi.mocked(useBackButton)).toHaveBeenCalledWith(expect.any(Function))
  })

  it('navigates to / when back callback called on first step', async () => {
    const { useBackButton } = await import('../../hooks/useTelegram')
    renderSurvey()
    // Extract the callback passed to useBackButton and invoke it
    const backFn = vi.mocked(useBackButton).mock.calls[0]?.[0]
    backFn?.()
    expect(mockNavigate).toHaveBeenCalledWith('/')
  })
})
