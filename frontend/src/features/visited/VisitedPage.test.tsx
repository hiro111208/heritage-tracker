import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { VisitedPage } from './VisitedPage'
import { AuthContext } from '../auth/useAuth'
import type { Session } from '@supabase/supabase-js'

const listVisitedSites = vi.fn()
const getSite = vi.fn()

vi.mock('../../api/visited', () => ({
  listVisitedSites: (...args: unknown[]) => listVisitedSites(...args),
  markVisited: vi.fn(),
  unmarkVisited: vi.fn(),
}))

vi.mock('../../api/catalogue', () => ({
  getSite: (...args: unknown[]) => getSite(...args),
}))

const LocationProbe = () => {
  const location = useLocation()
  return <div data-testid="location">{`${location.pathname}${location.search}`}</div>
}

describe('VisitedPage', () => {
  it('shows a sign-in prompt and does not call visited APIs when signed out', () => {
    render(
      <AuthContext.Provider
        value={{
          session: null,
          loading: false,
          signIn: async () => undefined,
          signOut: async () => undefined,
        }}
      >
        <MemoryRouter>
          <VisitedPage />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(screen.getByText('Sign in to view your visited list.')).toBeInTheDocument()
    expect(listVisitedSites).not.toHaveBeenCalled()
  })

  it('opens the detail modal from a visited item without changing the visited URL', async () => {
    const user = userEvent.setup()
    listVisitedSites.mockResolvedValue({
      data: [
        {
          id: 2,
          name: 'Historic Centre of Rome',
          category: 'Cultural',
          countries: [{ code: 'IT', name: 'Italy' }],
          inscriptionYear: 1980,
          visited: true,
          visitedAt: '2026-12-19T00:00:00Z',
        },
      ],
      pagination: { page: 1, limit: 20, totalItems: 1, totalPages: 1 },
    })
    getSite.mockResolvedValue({
      data: {
        id: 2,
        name: 'Historic Centre of Rome',
        category: 'Cultural',
        countries: [{ code: 'IT', name: 'Italy' }],
        inscriptionYear: 1980,
        shortDescription: 'A historic centre.',
        description: 'Rome details',
        justification: 'Outstanding value',
        visited: true,
      },
    })

    render(
      <AuthContext.Provider
        value={{
          session: { access_token: 'token' } as Session,
          loading: false,
          signIn: async () => undefined,
          signOut: async () => undefined,
        }}
      >
        <MemoryRouter initialEntries={['/visited?page=1']}>
          <VisitedPage />
          <LocationProbe />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    await user.click(await screen.findByRole('button', { name: 'Historic Centre of Rome' }))
    const dialog = await screen.findByRole('dialog')
    expect(dialog).toHaveTextContent('Rome details')
    expect(screen.getByTestId('location')).toHaveTextContent('/visited?page=1')
  })
})
