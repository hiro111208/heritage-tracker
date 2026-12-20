import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { SiteDetailModal } from './SiteDetailModal'
import { AuthContext } from '../auth/useAuth'
import { ApiRequestError } from '../../api/client'
import type { Session } from '@supabase/supabase-js'

const getSite = vi.fn()
const markVisited = vi.fn()
const unmarkVisited = vi.fn()

vi.mock('../../api/catalogue', () => ({
  getSite: (...args: unknown[]) => getSite(...args),
}))

vi.mock('../../api/visited', () => ({
  markVisited: (...args: unknown[]) => markVisited(...args),
  unmarkVisited: (...args: unknown[]) => unmarkVisited(...args),
}))

const detail = {
  id: 2,
  name: 'Historic Centre of Rome',
  category: 'Cultural',
  countries: [
    { code: 'VA', name: 'Holy See' },
    { code: 'IT', name: 'Italy' },
  ],
  inscriptionYear: null,
  shortDescription: null,
  description: null,
  justification: null,
  visited: false,
}

const renderModal = ({
  session = null,
  onClose = vi.fn(),
  onVisitedChange = vi.fn(),
}: {
  session?: Session | null
  onClose?: () => void
  onVisitedChange?: (siteID: number, visited: boolean) => void
} = {}) =>
  render(
    <AuthContext.Provider
      value={{
        session,
        loading: false,
        signIn: async () => undefined,
        signOut: async () => undefined,
      }}
    >
      <SiteDetailModal siteID="2" open onClose={onClose} onVisitedChange={onVisitedChange} />
    </AuthContext.Provider>,
  )

describe('SiteDetailModal', () => {
  it('renders detail fields and nullable values as unavailable text', async () => {
    getSite.mockResolvedValue({ data: detail })
    renderModal()

    expect(await screen.findByRole('dialog')).toBeInTheDocument()
    expect(screen.getByText('Historic Centre of Rome')).toBeInTheDocument()
    expect(screen.getByText('Cultural')).toBeInTheDocument()
    expect(screen.getByText('Holy See')).toBeInTheDocument()
    expect(screen.getByText('Italy')).toBeInTheDocument()
    expect(screen.getByText('Inscription year: Unavailable')).toBeInTheDocument()
    expect(screen.getByText('Short description: Unavailable')).toBeInTheDocument()
    expect(screen.getByText('Description: Unavailable')).toBeInTheDocument()
    expect(screen.getByText('Justification: Unavailable')).toBeInTheDocument()
    expect(screen.queryByText('null')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Mark visited' })).not.toBeInTheDocument()
  })

  it('closes with the close control, Escape, and backdrop click', async () => {
    const user = userEvent.setup()
    getSite.mockResolvedValue({ data: detail })
    const onClose = vi.fn()
    renderModal({ onClose })

    await screen.findByRole('dialog')
    await user.click(screen.getByRole('button', { name: 'Close' }))
    expect(onClose).toHaveBeenCalledTimes(1)

    onClose.mockClear()
    await user.keyboard('{Escape}')
    expect(onClose).toHaveBeenCalledTimes(1)

    onClose.mockClear()
    await user.click(document.querySelector('.MuiBackdrop-root') as Element)
    expect(onClose).toHaveBeenCalledTimes(1)
  })

  it('shows a not-found state for a missing property', async () => {
    getSite.mockRejectedValue(new ApiRequestError(404, 'NOT_FOUND', 'missing'))
    renderModal()

    expect(await screen.findByText('This property was not found.')).toBeInTheDocument()
  })

  it('shows a retryable error when loading fails', async () => {
    const user = userEvent.setup()
    getSite.mockRejectedValueOnce(new Error('network')).mockResolvedValueOnce({ data: detail })
    renderModal()

    expect(await screen.findByText('Unable to load this property.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Retry' }))
    expect(await screen.findByText('Historic Centre of Rome')).toBeInTheDocument()
  })

  it('marks a property visited only after a successful response', async () => {
    const user = userEvent.setup()
    getSite.mockResolvedValue({ data: detail })
    markVisited.mockResolvedValue(undefined)
    const onVisitedChange = vi.fn()
    renderModal({
      session: { access_token: 'token' } as Session,
      onVisitedChange,
    })

    await user.click(await screen.findByRole('button', { name: 'Mark visited' }))
    expect(markVisited).toHaveBeenCalledWith(2)
    expect(await screen.findByRole('button', { name: 'Remove visited' })).toBeInTheDocument()
    expect(onVisitedChange).toHaveBeenCalledWith(2, true)
  })
})
