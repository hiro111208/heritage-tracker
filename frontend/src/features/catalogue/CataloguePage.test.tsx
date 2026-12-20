import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { CataloguePage } from './CataloguePage'
import { AuthContext } from '../auth/useAuth'

const listSites = vi.fn()
const listCountries = vi.fn()
const getSite = vi.fn()

vi.mock('../../api/catalogue', () => ({
  listSites: (...args: unknown[]) => listSites(...args),
  listCountries: (...args: unknown[]) => listCountries(...args),
  getSite: (...args: unknown[]) => getSite(...args),
}))

vi.mock('../../api/visited', () => ({
  markVisited: vi.fn(),
  unmarkVisited: vi.fn(),
}))

const LocationProbe = () => {
  const location = useLocation()
  return <div data-testid="location">{`${location.pathname}${location.search}`}</div>
}

const renderCatalogue = (path = '/') =>
  render(
    <AuthContext.Provider
      value={{
        session: null,
        loading: false,
        signIn: async () => undefined,
        signOut: async () => undefined,
      }}
    >
      <MemoryRouter initialEntries={[path]}>
        <CataloguePage />
        <LocationProbe />
      </MemoryRouter>
    </AuthContext.Provider>,
  )

describe('CataloguePage', () => {
  beforeEach(() => {
    listSites.mockReset()
    listCountries.mockReset()
    getSite.mockReset()
    getSite.mockResolvedValue({
      data: {
        id: 1,
        name: '<script>alert(1)</script> Fuji',
        category: 'Cultural',
        countries: [{ code: 'JP', name: 'Japan' }],
        inscriptionYear: 2013,
        shortDescription: 'A sacred mountain.',
        description: 'Fuji details',
        justification: 'Outstanding value',
        visited: false,
      },
    })
    listCountries.mockResolvedValue({
      data: [
        { code: 'FR', name: 'France' },
        { code: 'JP', name: 'Japan' },
      ],
    })
    listSites.mockResolvedValue({
      data: [
        {
          id: 1,
          name: '<script>alert(1)</script> Fuji',
          category: 'Cultural',
          countries: [{ code: 'JP', name: 'Japan' }],
          inscriptionYear: 2013,
          visited: false,
        },
      ],
      pagination: { page: 1, limit: 20, totalItems: 1, totalPages: 1 },
    })
  })

  it('renders cards and requests 20 items per page', async () => {
    renderCatalogue()
    expect(await screen.findByText('<script>alert(1)</script> Fuji')).toBeInTheDocument()
    expect(screen.getByText('Cultural')).toBeInTheDocument()
    expect(screen.getByText('Japan')).toBeInTheDocument()
    expect(screen.queryByText('Visited')).not.toBeInTheDocument()
    await waitFor(() => {
      expect(listSites).toHaveBeenCalledWith(expect.objectContaining({ limit: 20, page: 1 }))
    })
  })

  it('does not search until Search is clicked', async () => {
    const user = userEvent.setup()
    renderCatalogue()
    await screen.findByText('<script>alert(1)</script> Fuji')
    listSites.mockClear()
    await user.type(screen.getByRole('textbox', { name: 'Keyword' }), 'fuji')
    expect(listSites).not.toHaveBeenCalled()
    await user.click(screen.getByRole('button', { name: 'Search' }))
    await waitFor(() => {
      expect(listSites).toHaveBeenCalled()
    })
  })

  it('opens the detail modal from a card without changing the catalogue URL', async () => {
    const user = userEvent.setup()
    renderCatalogue('/?keyword=fuji&country=JP&page=1')
    await screen.findByText('<script>alert(1)</script> Fuji')

    await user.click(screen.getByRole('button', { name: '<script>alert(1)</script> Fuji' }))

    const dialog = await screen.findByRole('dialog')
    expect(dialog).toHaveTextContent('Fuji details')
    expect(screen.getByTestId('location')).toHaveTextContent('/?keyword=fuji&country=JP&page=1')
    expect(getSite).toHaveBeenCalledWith('1')
  })
})
