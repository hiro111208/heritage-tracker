import { useEffect } from 'react'
import { Container } from '@mui/material'
import { Navigate, Route, Routes, useNavigate } from 'react-router-dom'
import { AppHeader } from '../components/AppHeader'
import { CataloguePage } from '../features/catalogue/CataloguePage'
import { SiteDetailRedirect } from '../features/site-detail/SiteDetailRedirect'
import { VisitedPage } from '../features/visited/VisitedPage'
import { useAuth } from '../features/auth/useAuth'
import { consumeReturnTo } from '../features/auth/returnTo'

const ReturnToHandler = () => {
  const { session } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    if (!session) return
    const returnTo = consumeReturnTo()
    if (returnTo) {
      navigate(returnTo, { replace: true })
    }
  }, [navigate, session])

  return null
}

export const App = () => (
  <>
    <AppHeader />
    <ReturnToHandler />
    <Container sx={{ py: 4 }}>
      <Routes>
        <Route path="/" element={<CataloguePage />} />
        <Route path="/sites/:siteID" element={<SiteDetailRedirect />} />
        <Route path="/visited" element={<VisitedPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </Container>
  </>
)
