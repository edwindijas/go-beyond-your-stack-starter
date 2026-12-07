import { UserMenu } from '../user-menu';
import { NavItem } from './NavItem';
import { navEntries } from './navigation';
import {
  StyledBrand,
  StyledNav,
  StyledNavList,
  StyledSidebar,
  StyledUserMenuSlot,
} from './Sidebar.styles';

export interface SidebarProps {
  user: { name: string; initials: string };
  onLogout: () => void;
  logoutPending?: boolean;
  /** Called after any link is selected. */
  onNavigate?: () => void;
  /** Lets AppShell reference the sidebar (aria-controls). */
  id?: string;
  /** Lets AppShell restyle the sidebar as a drawer, e.g. `styled(Sidebar)`. */
  className?: string;
}

export const Sidebar = ({
  user,
  onLogout,
  logoutPending,
  onNavigate,
  id,
  className,
}: SidebarProps) => (
  <StyledSidebar id={id} className={className}>
    <StyledBrand to="/dashboard" onClick={onNavigate}>
      DeepDive
    </StyledBrand>
    <StyledNav aria-label="Main">
      <StyledNavList>
        {navEntries.map((entry) => (
          <li key={entry.to}>
            <NavItem {...entry} onNavigate={onNavigate} />
          </li>
        ))}
      </StyledNavList>
    </StyledNav>
    <StyledUserMenuSlot>
      <UserMenu
        name={user.name}
        initials={user.initials}
        onLogout={onLogout}
        logoutPending={logoutPending}
        onNavigate={onNavigate}
      />
    </StyledUserMenuSlot>
  </StyledSidebar>
);
