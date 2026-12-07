import { NavLink } from 'react-router';
import styled from 'styled-components';

export const StyledNavLink = styled(NavLink)`
  display: block;
  color: inherit;
  text-decoration: none;
  border-radius: ${({ theme }) => theme.spacing.sm};
  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }
`;

export const StyledNavItem = styled.span<{ $active: boolean }>`
  display: flex;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  background: ${({ theme, $active }) => ($active ? theme.colors.surface : 'transparent')};
  color: ${({ theme, $active }) => ($active ? theme.colors.text : theme.colors.mutedText)};
  font-weight: ${({ $active }) => ($active ? 600 : 500)};
  border-radius: ${({ theme }) => theme.spacing.sm};
  ${StyledNavLink}:hover &,
  ${StyledNavLink}:focus-visible & {
    background: ${({ theme }) => theme.colors.surface};
    color: ${({ theme }) => theme.colors.text};
  }
`;

export const StyledNavIcon = styled.span`
  display: inline-flex;
  flex: none;
`;

export const StyledNavLabel = styled.span`
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
`;
