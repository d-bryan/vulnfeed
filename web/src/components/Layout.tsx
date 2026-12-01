import MenuIcon from '@mui/icons-material/Menu';
import {
  AppBar,
  Box,
  Drawer,
  IconButton,
  List,
  ListItemButton,
  ListItemText,
  ListSubheader,
  Toolbar,
  Typography,
} from '@mui/material';
import { useState, type ReactNode } from 'react';
import { NavLink } from 'react-router';
import { ColorModeToggle } from './ColorModeToggle';
import { ServerStatus } from './ServerStatus';
import { VersionFooter } from './VersionFooter';

const DRAWER_WIDTH = 220;

type NavItem = { label: string; to: string; end?: boolean };
const NAV: { group?: string; items: NavItem[] }[] = [
  { items: [{ label: 'Sources', to: '/', end: true }] },
  {
    group: 'CVE',
    items: [
      { label: 'Lookup', to: '/cves', end: true },
      { label: 'Batch', to: '/cves/batch' },
      { label: 'Browse', to: '/cves/browse' },
      { label: 'Advisories', to: '/cves/advisories' },
    ],
  },
  {
    items: [
      { label: 'CPE', to: '/cpes' },
      { label: 'OVAL', to: '/oval' },
      { label: 'MSRC', to: '/msrc' },
    ],
  },
];

function NavList({ onNavigate }: { onNavigate?: () => void }) {
  return (
    <Box component="nav" aria-label="Screens">
      {NAV.map((section, i) => (
        <List
          key={i}
          dense
          subheader={section.group && <ListSubheader disableSticky>{section.group}</ListSubheader>}
        >
          {section.items.map((item) => (
            <ListItemButton
              key={item.to}
              component={NavLink}
              to={item.to}
              end={item.end}
              onClick={onNavigate}
              sx={{ pl: section.group ? 3 : 2, '&.active': { bgcolor: 'action.selected' } }}
            >
              <ListItemText primary={item.label} />
            </ListItemButton>
          ))}
        </List>
      ))}
    </Box>
  );
}

/** App bar, screen navigation (a permanent drawer from md up), content and version footer. */
export function Layout({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState(false);
  return (
    <Box sx={{ display: 'flex', minHeight: '100vh' }}>
      <AppBar position="fixed" sx={{ zIndex: (t) => t.zIndex.drawer + 1 }}>
        <Toolbar>
          <IconButton
            color="inherit"
            edge="start"
            aria-label="Open navigation"
            onClick={() => setOpen(true)}
            sx={{ mr: 1, display: { md: 'none' } }}
          >
            <MenuIcon />
          </IconButton>
          <Typography variant="h6" sx={{ flexGrow: 1, fontWeight: 600 }}>
            vulnfeed explorer
          </Typography>
          <ServerStatus />
          <ColorModeToggle />
        </Toolbar>
      </AppBar>
      <Drawer
        variant="temporary"
        open={open}
        onClose={() => setOpen(false)}
        ModalProps={{ keepMounted: true }}
        sx={{ display: { xs: 'block', md: 'none' }, '& .MuiDrawer-paper': { width: DRAWER_WIDTH } }}
      >
        <Toolbar />
        <NavList onNavigate={() => setOpen(false)} />
      </Drawer>
      <Drawer
        variant="permanent"
        sx={{
          display: { xs: 'none', md: 'block' },
          width: DRAWER_WIDTH,
          flexShrink: 0,
          '& .MuiDrawer-paper': { width: DRAWER_WIDTH, boxSizing: 'border-box' },
        }}
      >
        <Toolbar />
        <NavList />
      </Drawer>
      <Box sx={{ flexGrow: 1, minWidth: 0, display: 'flex', flexDirection: 'column' }}>
        <Toolbar />
        <Box
          component="main"
          sx={{ flexGrow: 1, p: { xs: 2, md: 3 }, maxWidth: 1200, width: '100%' }}
        >
          {children}
        </Box>
        <VersionFooter />
      </Box>
    </Box>
  );
}
