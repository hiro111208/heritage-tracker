import { Alert, Box, Button, CircularProgress, Typography } from '@mui/material'

export const LoadingState = ({ label = 'Loading…' }: { label?: string }) => (
  <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, py: 4 }}>
    <CircularProgress size={24} />
    <Typography>{label}</Typography>
  </Box>
)

export const EmptyState = ({ message }: { message: string }) => (
  <Typography sx={{ py: 4 }}>{message}</Typography>
)

export const ErrorState = ({ message, onRetry }: { message: string; onRetry: () => void }) => (
  <Alert
    severity="error"
    action={
      <Button color="inherit" size="small" onClick={onRetry}>
        Retry
      </Button>
    }
  >
    {message}
  </Alert>
)
