import type { ApiError } from './types'

const apiBaseUrl = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'

export class ApiRequestError extends Error {
  status: number
  code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

type TokenProvider = () => Promise<string | null>

let tokenProvider: TokenProvider = async () => null

export const setTokenProvider = (provider: TokenProvider) => {
  tokenProvider = provider
}

export const apiFetch = async (path: string, init: RequestInit = {}): Promise<Response> => {
  const headers = new Headers(init.headers)
  const token = await tokenProvider()
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const response = await fetch(`${apiBaseUrl}${path}`, {
    ...init,
    headers,
  })

  if (!response.ok) {
    let code = 'INTERNAL_SERVER_ERROR'
    let message = 'Unexpected server-side failure.'
    try {
      const payload = (await response.json()) as ApiError
      code = payload.error?.code ?? code
      message = payload.error?.message ?? message
    } catch {
      // Keep the generic error when the body is empty or not JSON.
    }
    throw new ApiRequestError(response.status, code, message)
  }

  return response
}

export const apiGet = async <T>(path: string): Promise<T> => {
  const response = await apiFetch(path)
  return (await response.json()) as T
}
