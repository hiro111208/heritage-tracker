import { useEffect, useState } from 'react'
import {
  Box,
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  Typography,
  useMediaQuery,
  useTheme,
} from '@mui/material'
import { getSite } from '../../api/catalogue'
import { ApiRequestError } from '../../api/client'
import { markVisited, unmarkVisited } from '../../api/visited'
import type { SiteDetail } from '../../api/types'
import { EmptyState, ErrorState, LoadingState } from '../../components/StatusViews'
import { useAuth } from '../auth/useAuth'

const displayText = (value: string | null) => value ?? 'Unavailable'

type Props = {
  siteID: string | null
  open: boolean
  onClose: () => void
  onVisitedChange?: (siteID: number, visited: boolean) => void
}

export const SiteDetailModal = ({ siteID, open, onClose, onVisitedChange }: Props) => {
  const { session } = useAuth()
  const theme = useTheme()
  const fullScreen = useMediaQuery(theme.breakpoints.down('sm'))
  const [site, setSite] = useState<SiteDetail | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [notFound, setNotFound] = useState(false)
  const [toggleError, setToggleError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    if (!open || !siteID) {
      return
    }

    let cancelled = false
    setLoading(true)
    setError(null)
    setNotFound(false)
    setToggleError(null)
    setSite(null)
    getSite(siteID)
      .then((response) => {
        if (!cancelled) setSite(response.data)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        if (err instanceof ApiRequestError && err.status === 404) {
          setNotFound(true)
          return
        }
        setError('Unable to load this property.')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [open, reloadKey, session, siteID])

  const toggleVisited = async () => {
    if (!site) return
    setBusy(true)
    setToggleError(null)
    try {
      if (site.visited) {
        await unmarkVisited(site.id)
      } else {
        await markVisited(site.id)
      }
      const visited = !site.visited
      setSite({ ...site, visited })
      onVisitedChange?.(site.id, visited)
    } catch {
      setToggleError('Unable to update visited status.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog
      open={open}
      onClose={onClose}
      fullWidth
      maxWidth="sm"
      fullScreen={fullScreen}
      aria-labelledby="site-detail-title"
    >
      <DialogTitle id="site-detail-title">{site?.name ?? 'Property details'}</DialogTitle>
      <DialogContent dividers>
        {loading ? <LoadingState label="Loading property…" /> : null}
        {notFound ? <EmptyState message="This property was not found." /> : null}
        {error ? <ErrorState message={error} onRetry={() => setReloadKey((value) => value + 1)} /> : null}
        {site ? (
          <Box>
            <Typography>{site.category}</Typography>
            <Stack direction="row" spacing={1} sx={{ mt: 1, flexWrap: 'wrap' }}>
              {site.countries.map((country) => (
                <Chip key={country.code} label={country.name} />
              ))}
            </Stack>
            <Typography sx={{ mt: 2 }}>Inscription year: {site.inscriptionYear ?? 'Unavailable'}</Typography>
            <Typography sx={{ mt: 2 }}>Short description: {displayText(site.shortDescription)}</Typography>
            <Typography sx={{ mt: 2 }}>Description: {displayText(site.description)}</Typography>
            <Typography sx={{ mt: 2 }}>Justification: {displayText(site.justification)}</Typography>
            {session ? (
              <Box sx={{ mt: 3 }}>
                <Typography>{site.visited ? 'Visited' : 'Not visited'}</Typography>
                <Button disabled={busy} onClick={() => void toggleVisited()}>
                  {site.visited ? 'Remove visited' : 'Mark visited'}
                </Button>
              </Box>
            ) : null}
            {toggleError ? (
              <ErrorState message={toggleError} onRetry={() => setToggleError(null)} />
            ) : null}
          </Box>
        ) : null}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>Close</Button>
      </DialogActions>
    </Dialog>
  )
}
