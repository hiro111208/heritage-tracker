import { useEffect, useState } from 'react'
import { Box, Button, List, ListItem, ListItemText, Typography } from '@mui/material'
import { useSearchParams } from 'react-router-dom'
import { listVisitedSites } from '../../api/visited'
import type { VisitedSite } from '../../api/types'
import { EmptyState, ErrorState, LoadingState } from '../../components/StatusViews'
import { PaginationBar } from '../../components/PaginationBar'
import { useAuth } from '../auth/useAuth'
import { SiteDetailModal } from '../site-detail/SiteDetailModal'

export const VisitedPage = () => {
  const { session, signIn } = useAuth()
  const [searchParams, setSearchParams] = useSearchParams()
  const page = Number.parseInt(searchParams.get('page') ?? '1', 10) || 1
  const [items, setItems] = useState<VisitedSite[]>([])
  const [totalPages, setTotalPages] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [reloadKey, setReloadKey] = useState(0)
  const [selectedSiteID, setSelectedSiteID] = useState<string | null>(null)

  useEffect(() => {
    if (!session) {
      setItems([])
      return
    }
    let cancelled = false
    setLoading(true)
    setError(null)
    listVisitedSites(page, 20)
      .then((response) => {
        if (cancelled) return
        setItems(response.data)
        setTotalPages(response.pagination.totalPages)
      })
      .catch(() => {
        if (!cancelled) setError('Unable to load visited properties.')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [page, reloadKey, session])

  if (!session) {
    return (
      <Box>
        <Typography variant="h5">Visited properties</Typography>
        <Typography sx={{ my: 2 }}>Sign in to view your visited list.</Typography>
        <Button variant="contained" onClick={() => void signIn()}>
          Sign in
        </Button>
      </Box>
    )
  }

  return (
    <Box>
      <Typography variant="h5">Visited properties</Typography>
      {loading ? <LoadingState label="Loading visited properties…" /> : null}
      {error ? <ErrorState message={error} onRetry={() => setReloadKey((value) => value + 1)} /> : null}
      {!loading && !error && items.length === 0 ? (
        <EmptyState message="You have not marked any properties as visited." />
      ) : null}
      {!loading && !error && items.length > 0 ? (
        <List>
          {items.map((item) => (
            <ListItem
              key={item.id}
              component="button"
              aria-label={item.name}
              onClick={() => setSelectedSiteID(String(item.id))}
              sx={{ width: '100%', textAlign: 'left' }}
            >
              <ListItemText
                primary={item.name}
                secondary={`${item.category} · ${item.countries.map((country) => country.name).join(', ')}`}
              />
            </ListItem>
          ))}
        </List>
      ) : null}
      {!loading && !error ? (
        <PaginationBar
          page={page}
          totalPages={totalPages}
          onPageChange={(nextPage) => setSearchParams({ page: String(nextPage) })}
        />
      ) : null}
      <SiteDetailModal
        siteID={selectedSiteID}
        open={selectedSiteID !== null}
        onClose={() => setSelectedSiteID(null)}
        onVisitedChange={(_siteID, visited) => {
          if (!visited) {
            setReloadKey((value) => value + 1)
          }
        }}
      />
    </Box>
  )
}
