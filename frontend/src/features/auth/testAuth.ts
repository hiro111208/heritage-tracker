const TEST_TOKEN_KEY = 'heritage-tracker.testToken'
const TEST_USER_KEY = 'heritage-tracker.testUser'

export const isTestAuthEnabled = import.meta.env.VITE_ENABLE_TEST_AUTH === 'true'

export const getTestAccessToken = () => {
  if (!isTestAuthEnabled) return null
  return localStorage.getItem(TEST_TOKEN_KEY)
}

export const setTestSession = (user: 'A' | 'B', token: string) => {
  localStorage.setItem(TEST_USER_KEY, user)
  localStorage.setItem(TEST_TOKEN_KEY, token)
}

export const clearTestSession = () => {
  localStorage.removeItem(TEST_USER_KEY)
  localStorage.removeItem(TEST_TOKEN_KEY)
}

export const getTestUser = () => localStorage.getItem(TEST_USER_KEY)
