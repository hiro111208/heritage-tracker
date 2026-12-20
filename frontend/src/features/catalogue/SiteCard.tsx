import { Button, Card, CardActions, CardContent, Chip, Stack, Typography } from '@mui/material'
import type { SiteSummary } from '../../api/types'

type Props = {
  site: SiteSummary
  signedIn: boolean
  busy: boolean
  minHeight?: number
  onOpenDetail: (site: SiteSummary) => void
  onToggleVisited: (site: SiteSummary) => void
}

export const SiteCard = ({ site, signedIn, busy, minHeight, onOpenDetail, onToggleVisited }: Props) => (
  <Card
    data-site-card=""
    sx={{
      width: '100%',
      height: '100%',
      minHeight,
      display: 'flex',
      flexDirection: 'column',
    }}
  >
    <CardContent sx={{ flexGrow: 1 }}>
      <Typography
        variant="h6"
        component="button"
        onClick={() => onOpenDetail(site)}
        sx={{
          display: 'block',
          width: '100%',
          p: 0,
          border: 0,
          background: 'none',
          color: 'inherit',
          textAlign: 'left',
          cursor: 'pointer',
          overflowWrap: 'break-word',
        }}
      >
        {site.name}
      </Typography>
      <Typography color="text.secondary">{site.category}</Typography>
      <Stack direction="row" spacing={1} sx={{ mt: 1, flexWrap: 'wrap' }}>
        {site.countries.map((country) => (
          <Chip key={country.code} label={country.name} size="small" />
        ))}
      </Stack>
      {signedIn ? (
        <Typography sx={{ mt: 1 }}>{site.visited ? 'Visited' : 'Not visited'}</Typography>
      ) : null}
    </CardContent>
    {signedIn ? (
      <CardActions>
        <Button disabled={busy} onClick={() => onToggleVisited(site)}>
          {site.visited ? 'Remove visited' : 'Mark visited'}
        </Button>
      </CardActions>
    ) : null}
  </Card>
)
