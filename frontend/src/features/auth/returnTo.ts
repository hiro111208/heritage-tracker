const RETURN_TO_KEY = 'heritage-tracker.returnTo'

export const rememberReturnTo = (path: string) => {
  sessionStorage.setItem(RETURN_TO_KEY, path)
}

export const consumeReturnTo = () => {
  const value = sessionStorage.getItem(RETURN_TO_KEY)
  sessionStorage.removeItem(RETURN_TO_KEY)
  return value
}
