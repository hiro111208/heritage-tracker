import { useState } from 'react'
import MenuIcon from '@mui/icons-material/Menu'
import { AppBar, Box, Button, Drawer, IconButton, Stack, Toolbar, Typography } from '@mui/material'
import { Link as RouterLink, useLocation } from 'react-router-dom'
import { isTestAuthEnabled, setTestSession } from '../features/auth/testAuth'
import { useAuth } from '../features/auth/useAuth'

type Layout = 'bar' | 'drawer'

const HeaderActions = ({ layout, onActivate }: { layout: Layout; onActivate?: () => void }) => {
  const { session, signIn, signOut } = useAuth()
  const location = useLocation()
  const inDrawer = layout === 'drawer'
  const buttonProps = {
    color: 'inherit' as const,
    fullWidth: inDrawer,
    onClick: onActivate,
    sx: inDrawer ? { justifyContent: 'flex-start', color: 'text.primary' } : undefined,
  }

  return (
    <>
      <Button {...buttonProps} component={RouterLink} to={`/${location.search}`}>
        Catalogue
      </Button>
      <Button {...buttonProps} component={RouterLink} to="/visited">
        Visited
      </Button>
      {session ? (
        <Button
          {...buttonProps}
          onClick={() => {
            onActivate?.()
            void signOut()
          }}
        >
          Sign out
        </Button>
      ) : (
        <Button
          {...buttonProps}
          onClick={() => {
            onActivate?.()
            void signIn()
          }}
        >
          Sign in
        </Button>
      )}
      {isTestAuthEnabled && !session ? (
        <>
          <Button
            {...buttonProps}
            onClick={() => {
              onActivate?.()
              const token = import.meta.env.VITE_TEST_AUTH_TOKEN_A
              if (token) {
                setTestSession('A', token)
                window.location.reload()
              }
            }}
          >
            Test sign in A
          </Button>
          <Button
            {...buttonProps}
            onClick={() => {
              onActivate?.()
              const token = import.meta.env.VITE_TEST_AUTH_TOKEN_B
              if (token) {
                setTestSession('B', token)
                window.location.reload()
              }
            }}
          >
            Test sign in B
          </Button>
        </>
      ) : null}
    </>
  )
}

export const AppHeader = () => {
  const [menuOpen, setMenuOpen] = useState(false)
  const closeMenu = () => setMenuOpen(false)

  return (
    <AppBar position="static">
      <Toolbar sx={{ gap: 1 }}>
        <Typography variant="h6" component="h1" noWrap sx={{ flexGrow: 1, minWidth: 0 }}>
          Heritage Tracker
        </Typography>
        <Box sx={{ display: { xs: 'none', md: 'flex' }, alignItems: 'center', gap: 1 }}>
          <HeaderActions layout="bar" />
        </Box>
        <IconButton
          color="inherit"
          aria-label="Open menu"
          aria-expanded={menuOpen}
          aria-controls="app-header-menu"
          onClick={() => setMenuOpen(true)}
          sx={{ display: { xs: 'inline-flex', md: 'none' } }}
        >
          <MenuIcon />
        </IconButton>
      </Toolbar>
      <Drawer
        anchor="right"
        id="app-header-menu"
        open={menuOpen}
        onClose={closeMenu}
        slotProps={{ paper: { sx: { width: 'min(100%, 20rem)' } } }}
      >
        <Stack component="nav" spacing={1} sx={{ p: 2 }}>
          <HeaderActions layout="drawer" onActivate={closeMenu} />
        </Stack>
      </Drawer>
    </AppBar>
  )
}
