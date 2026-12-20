import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { App } from './App'
import { AuthContext } from '../features/auth/useAuth'

vi.mock('../api/catalogue', () => ({
  listSites: vi.fn().mockResolvedValue({
    data: [
      {
        id: 2,
        name: 'Historic Centre of Rome',
        category: 'Cultural',
        countries: [{ code: 'IT', name: 'Italy' }],
        inscriptionYear: 1980,
        visited: false,
      },
    ],
    pagination: { page: 1, limit: 20, totalItems: 1, totalPages: 1 },
  }),
  listCountries: vi.fn().mockResolvedValue({ data: [{ code: 'IT', name: 'Italy' }] }),
  getSite: vi.fn().mockResolvedValue({
    data: {
      id: 2,
      name: 'Historic Centre of Rome',
      category: 'Cultural',
      countries: [{ code: 'IT', name: 'Italy' }],
      inscriptionYear: 1980,
      shortDescription: 'A historic centre.',
      description: 'Rome details',
      justification: 'Outstanding value',
      visited: false,
    },
  }),
}))

vi.mock('../api/visited', () => ({
  listVisitedSites: vi.fn(),
  markVisited: vi.fn(),
  unmarkVisited: vi.fn(),
}))

describe('App', () => {
  it('redirects /sites/:siteID to the catalogue and opens that property modal', async () => {
    render(
      <AuthContext.Provider
        value={{
          session: null,
          loading: false,
          signIn: async () => undefined,
          signOut: async () => undefined,
        }}
      >
        <MemoryRouter initialEntries={['/sites/2']}>
          <App />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    const dialog = await screen.findByRole('dialog')
    expect(dialog).toBeInTheDocument()
    expect(dialog).toHaveTextContent('Historic Centre of Rome')
    expect(screen.getByRole('button', { name: 'Search', hidden: true })).toBeInTheDocument()
  })
})
