import type { ComponentType } from 'react';
import { StyledNavIcon, StyledNavItem, StyledNavLabel, StyledNavLink } from './NavItem.styles';

export interface NavItemProps {
  label: string;
  to: string;
  Icon: ComponentType;
  onNavigate?: () => void;
}

export const NavItem = ({ label, to, Icon, onNavigate }: NavItemProps) => (
  <StyledNavLink to={to} end onClick={onNavigate}>
    {({ isActive }) => (
      <StyledNavItem $active={isActive}>
        <StyledNavIcon>
          <Icon />
        </StyledNavIcon>
        <StyledNavLabel>{label}</StyledNavLabel>
      </StyledNavItem>
    )}
  </StyledNavLink>
);
