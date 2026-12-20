import { Navigate, useParams } from 'react-router-dom'
import { rememberOpenSiteId } from './openSiteIntent'

export const SiteDetailRedirect = () => {
  const { siteID = '' } = useParams()
  rememberOpenSiteId(siteID)
  return <Navigate to="/" replace />
}
