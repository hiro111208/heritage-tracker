import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it } from 'vitest'
import { AppHeader } from './AppHeader'
import { AuthContext } from '../features/auth/useAuth'
import type { Session } from '@supabase/supabase-js'

const renderHeader = (session: Session | null = null) =>
  render(
    <AuthContext.Provider
      value={{
        session,
        loading: false,
        signIn: async () => undefined,
        signOut: async () => undefined,
      }}
    >
      <MemoryRouter>
        <AppHeader />
      </MemoryRouter>
    </AuthContext.Provider>,
  )

describe('AppHeader', () => {
  it('keeps the title visible and opens navigation from the menu', async () => {
    const user = userEvent.setup()
    renderHeader()

    expect(screen.getByRole('heading', { name: 'Heritage Tracker' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Open menu' }))

    expect(screen.getByRole('link', { name: 'Catalogue' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Visited' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
  })

  it('shows sign-out in the menu when signed in', async () => {
    const user = userEvent.setup()
    renderHeader({ access_token: 'token' } as Session)

    await user.click(screen.getByRole('button', { name: 'Open menu' }))
    expect(screen.getByRole('button', { name: 'Sign out' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Sign in' })).not.toBeInTheDocument()
  })
})