import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import { SetupPage } from './SetupPage'

const mocks = vi.hoisted(() => ({
  register: vi.fn(),
  getSystemConfig: vi.fn(),
  invalidateSystemConfig: vi.fn(),
}))
vi.mock('../../contexts/AuthContext', () => ({
  useAuth: () => ({ register: mocks.register }),
}))
vi.mock('../../contexts/LanguageContext', () => ({
  useLanguage: () => ({ language: 'en' }),
}))
vi.mock('../../lib/config', () => ({
  getSystemConfig: mocks.getSystemConfig,
  invalidateSystemConfig: mocks.invalidateSystemConfig,
}))

describe('first-run setup token', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.register.mockResolvedValue({ success: true })
  })
  afterEach(() => {
    cleanup()
  })

  function fillCredentials() {
    fireEvent.change(screen.getByPlaceholderText('you@example.com'), {
      target: { value: 'owner@example.test' },
    })
    fireEvent.change(screen.getByPlaceholderText('At least 8 characters'), {
      target: { value: 'test-only-password' },
    })
  }

  it('sends the setup token with the first registration', async () => {
    mocks.getSystemConfig.mockResolvedValue({
      initialized: false,
      setup_token_required: true,
    })
    render(<SetupPage />)
    fillCredentials()
    fireEvent.change(screen.getByLabelText('Setup token'), {
      target: { value: '  0123456789abcdef0123456789abcdef  ' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Get Started' }))

    await waitFor(() =>
      expect(mocks.register).toHaveBeenCalledWith(
        'owner@example.test',
        'test-only-password',
        undefined,
        'beginner',
        '0123456789abcdef0123456789abcdef'
      )
    )
  })

  it('shows the server rejection and stays on the setup screen', async () => {
    mocks.getSystemConfig.mockResolvedValue({
      initialized: false,
      setup_token_required: true,
    })
    mocks.register.mockResolvedValue({
      success: false,
      message: 'Invalid or missing setup token.',
    })
    render(<SetupPage />)
    fillCredentials()
    fireEvent.change(screen.getByLabelText('Setup token'), {
      target: { value: 'wrong-token' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Get Started' }))

    expect(
      await screen.findByText('Invalid or missing setup token.')
    ).toBeTruthy()
    expect(mocks.invalidateSystemConfig).not.toHaveBeenCalled()
  })

  it('hides the field for a server that does not ask for a token', async () => {
    mocks.getSystemConfig.mockResolvedValue({ initialized: false })
    render(<SetupPage />)
    await waitFor(() =>
      expect(screen.queryByLabelText('Setup token')).toBeNull()
    )
  })
})
