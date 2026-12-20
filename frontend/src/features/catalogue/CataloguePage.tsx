import { useEffect, useMemo, useState } from 'react'
import { Box, Button, Grid, MenuItem, Stack, TextField } from '@mui/material'
import { useSearchParams } from 'react-router-dom'
import { listCountries, listSites } from '../../api/catalogue'
import { markVisited, unmarkVisited } from '../../api/visited'
import type { Country, SiteSummary } from '../../api/types'
import { EmptyState, ErrorState, LoadingState } from '../../components/StatusViews'
import { PaginationBar } from '../../components/PaginationBar'
import { useAuth } from '../auth/useAuth'
import { clearOpenSiteId, peekOpenSiteId } from '../site-detail/openSiteIntent'
import { SiteDetailModal } from '../site-detail/SiteDetailModal'
import { readCatalogueParams, writeCatalogueParams } from './catalogueParams'
import { SiteCard } from './SiteCard'
import { useEqualCardHeight } from './useEqualCardHeight'

export const CataloguePage = () => {
  const { session } = useAuth()
  const [searchParams, setSearchParams] = useSearchParams()
  const applied = useMemo(() => readCatalogueParams(searchParams.toString()), [searchParams])
  const [keywordInput, setKeywordInput] = useState(applied.keyword)
  const [countryInput, setCountryInput] = useState(applied.country)
  const [countries, setCountries] = useState<Country[]>([])
  const [sites, setSites] = useState<SiteSummary[]>([])
  const [totalPages, setTotalPages] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [toggleError, setToggleError] = useState<string | null>(null)
  const [busySiteID, setBusySiteID] = useState<number | null>(null)
  const [reloadKey, setReloadKey] = useState(0)
  const [selectedSiteID, setSelectedSiteID] = useState<string | null>(() => peekOpenSiteId())
  const { containerRef, cardHeight } = useEqualCardHeight(
    `${loading ? 'loading' : 'ready'}:${sites.map((site) => site.id).join(',')}:${session ? 'signed-in' : 'anonymous'}`,
  )

  useEffect(() => {
    setKeywordInput(applied.keyword)
    setCountryInput(applied.country)
  }, [applied.country, applied.keyword])

  useEffect(() => {
    listCountries()
      .then((response) => setCountries(response.data))
      .catch(() => setCountries([]))
  }, [])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(null)
    listSites({
      keyword: applied.keyword,
      country: applied.country,
      page: applied.page,
      limit: 20,
    })
      .then((response) => {
        if (cancelled) return
        setSites(response.data)
        setTotalPages(response.pagination.totalPages)
      })
      .catch(() => {
        if (!cancelled) setError('Unable to load the catalogue.')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [applied.country, applied.keyword, applied.page, reloadKey, session])

  const applySearch = () => {
    setSearchParams(writeCatalogueParams({ keyword: keywordInput, country: countryInput, page: 1 }))
  }

  const changePage = (page: number) => {
    setSearchParams(writeCatalogueParams({ keyword: applied.keyword, country: applied.country, page }))
  }

  const toggleVisited = async (site: SiteSummary) => {
    setBusySiteID(site.id)
    setToggleError(null)
    try {
      if (site.visited) {
        await unmarkVisited(site.id)
      } else {
        await markVisited(site.id)
      }
      setSites((current) =>
        current.map((item) => (item.id === site.id ? { ...item, visited: !item.visited } : item)),
      )
    } catch {
      setToggleError('Unable to update visited status.')
    } finally {
      setBusySiteID(null)
    }
  }

  return (
    <Box>
      <Stack
        spacing={2}
        direction={{ xs: 'column', md: 'row' }}
        sx={{ mb: 3, alignItems: { xs: 'stretch', md: 'center' } }}
      >
        <TextField
          label="Keyword"
          value={keywordInput}
          onChange={(event) => setKeywordInput(event.target.value)}
          fullWidth
          sx={{ flexGrow: 1 }}
        />
        <TextField
          select
          label="Country"
          value={countryInput}
          onChange={(event) => setCountryInput(event.target.value)}
          fullWidth
          sx={{ minWidth: { md: 240 }, width: { md: 240 } }}
        >
          <MenuItem value="">All countries</MenuItem>
          {countries.map((country) => (
            <MenuItem key={country.code} value={country.code}>
              {country.name}
            </MenuItem>
          ))}
        </TextField>
        <Button
          variant="contained"
          onClick={applySearch}
          sx={{ height: { md: 56 }, px: { md: 3 }, flexShrink: 0 }}
        >
          Search
        </Button>
      </Stack>

      {toggleError ? <ErrorState message={toggleError} onRetry={() => setToggleError(null)} /> : null}
      {loading ? <LoadingState label="Loading catalogue…" /> : null}
      {error ? <ErrorState message={error} onRetry={() => setReloadKey((value) => value + 1)} /> : null}
      {!loading && !error && sites.length === 0 ? (
        <EmptyState message="No properties match the current filters." />
      ) : null}
      {!loading && !error && sites.length > 0 ? (
        <Box ref={containerRef}>
          <Grid container spacing={2} sx={{ alignItems: 'stretch' }}>
            {sites.map((site) => (
              <Grid key={site.id} size={{ xs: 12, md: 6 }} sx={{ display: 'flex' }}>
                <SiteCard
                  site={site}
                  signedIn={Boolean(session)}
                  busy={busySiteID === site.id}
                  minHeight={cardHeight}
                  onOpenDetail={(selected) => setSelectedSiteID(String(selected.id))}
                  onToggleVisited={toggleVisited}
                />
              </Grid>
            ))}
          </Grid>
        </Box>
      ) : null}
      {!loading && !error ? (
        <PaginationBar page={applied.page} totalPages={totalPages} onPageChange={changePage} />
      ) : null}
      <SiteDetailModal
        siteID={selectedSiteID}
        open={selectedSiteID !== null}
        onClose={() => {
          clearOpenSiteId()
          setSelectedSiteID(null)
        }}
        onVisitedChange={(siteID, visited) => {
          setSites((current) => current.map((item) => (item.id === siteID ? { ...item, visited } : item)))
        }}
      />
    </Box>
  )
}
