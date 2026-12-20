import { Button, Stack, Typography } from '@mui/material'

type Props = {
  page: number
  totalPages: number
  onPageChange: (page: number) => void
}

export const PaginationBar = ({ page, totalPages, onPageChange }: Props) => {
  const lastPage = Math.max(totalPages, 1)
  return (
    <Stack direction="row" spacing={2} sx={{ mt: 3, alignItems: 'center' }}>
      <Button disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
        Previous
      </Button>
      <Typography>
        Page {page} of {totalPages}
      </Typography>
      <Button disabled={totalPages === 0 || page >= lastPage} onClick={() => onPageChange(page + 1)}>
        Next
      </Button>
    </Stack>
  )
}
