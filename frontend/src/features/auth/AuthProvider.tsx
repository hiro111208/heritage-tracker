import { useEffect, useMemo, useState, type ReactNode } from 'react'
import type { Session } from '@supabase/supabase-js'
import { setTokenProvider } from '../../api/client'
import { rememberReturnTo } from './returnTo'
import { supabase } from './supabase'
import { clearTestSession, getTestAccessToken, isTestAuthEnabled, setTestSession } from './testAuth'
import { AuthContext, type AuthContextValue } from './useAuth'

const fakeSession = (token: string): Session =>
  ({
    access_token: token,
  }) as Session

export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [session, setSession] = useState<Session | null>(null)
  const [loading, setLoading] = useState(!isTestAuthEnabled && Boolean(supabase))

  useEffect(() => {
    setTokenProvider(async () => {
      const testToken = getTestAccessToken()
      if (testToken) return testToken
      if (!supabase) return null
      const { data } = await supabase.auth.getSession()
      return data.session?.access_token ?? null
    })

    if (isTestAuthEnabled) {
      const token = getTestAccessToken()
      setSession(token ? fakeSession(token) : null)
      setLoading(false)
      return
    }

    if (!supabase) {
      return
    }

    supabase.auth.getSession().then(({ data }) => {
      setSession(data.session)
      setLoading(false)
    })

    const { data } = supabase.auth.onAuthStateChange((_event, nextSession) => {
      setSession(nextSession)
    })

    return () => {
      data.subscription.unsubscribe()
    }
  }, [])

  const value = useMemo<AuthContextValue>(
    () => ({
      session,
      loading,
      signIn: async () => {
        rememberReturnTo(`${window.location.pathname}${window.location.search}`)
        if (isTestAuthEnabled) {
          const token = import.meta.env.VITE_TEST_AUTH_TOKEN_A
          if (!token) throw new Error('Test auth token is not configured.')
          setTestSession('A', token)
          setSession(fakeSession(token))
          return
        }
        if (!supabase) {
          throw new Error('Supabase is not configured.')
        }
        const { error } = await supabase.auth.signInWithOAuth({
          provider: 'google',
          options: { redirectTo: window.location.origin },
        })
        if (error) throw error
      },
      signOut: async () => {
        if (isTestAuthEnabled) {
          clearTestSession()
          setSession(null)
          return
        }
        if (!supabase) return
        await supabase.auth.signOut()
      },
    }),
    [session, loading],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
