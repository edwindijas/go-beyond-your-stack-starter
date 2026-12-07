import { useId, useRef, useState } from 'react';
import type { KeyboardEvent } from 'react';
import { Outlet, useLocation } from 'react-router';
import { MenuIcon } from '../icons';
import {
  StyledBackdrop,
  StyledContent,
  StyledDrawerSidebar,
  StyledFrame,
  StyledToggle,
  StyledTopBar,
  StyledTopBarBrand,
} from './AppShell.styles';

export interface AppShellProps {
  user: { name: string; initials: string };
  onLogout: () => void;
  logoutPending?: boolean;
}

export const AppShell = ({ user, onLogout, logoutPending }: AppShellProps) => {
  const sidebarId = useId();
  const toggleRef = useRef<HTMLButtonElement>(null);
  const { pathname } = useLocation();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [openedAt, setOpenedAt] = useState(pathname);

  // A location change closes the drawer without an effect.
  const open = drawerOpen && openedAt === pathname;

  const closeDrawer = () => setDrawerOpen(false);
  const toggleDrawer = () => {
    if (open) {
      setDrawerOpen(false);
      return;
    }
    setOpenedAt(pathname);
    setDrawerOpen(true);
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === 'Escape' && open) {
      closeDrawer();
      toggleRef.current?.focus();
    }
  };

  return (
    <StyledFrame onKeyDown={handleKeyDown}>
      <StyledTopBar>
        <StyledToggle
          ref={toggleRef}
          type="button"
          aria-label={open ? 'Close navigation' : 'Open navigation'}
          aria-expanded={open}
          aria-controls={sidebarId}
          onClick={toggleDrawer}
        >
          <MenuIcon />
        </StyledToggle>
        <StyledTopBarBrand to="/dashboard">DeepDive</StyledTopBarBrand>
      </StyledTopBar>
      {open ? <StyledBackdrop data-testid="drawer-backdrop" onClick={closeDrawer} /> : null}
      <StyledDrawerSidebar
        id={sidebarId}
        $open={open}
        user={user}
        onLogout={onLogout}
        logoutPending={logoutPending}
        onNavigate={closeDrawer}
      />
      <StyledContent>
        <Outlet />
      </StyledContent>
    </StyledFrame>
  );
};
