import { Link } from 'react-router';
import styled from 'styled-components';

const COMPACT = '@media (max-width: 767px)';

export const StyledSettings = styled.div`
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  gap: ${({ theme }) => theme.spacing.xl};
  align-items: start;
  max-width: 1040px;
  margin: 0 auto;

  ${COMPACT} {
    grid-template-columns: minmax(0, 1fr);
    gap: ${({ theme }) => theme.spacing.md};
  }
`;

export const StyledNav = styled.nav`
  position: sticky;
  top: 0;
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};

  ${COMPACT} {
    position: static;
    flex-direction: row;
    gap: ${({ theme }) => theme.spacing.sm};
    overflow-x: auto;
    padding-bottom: ${({ theme }) => theme.spacing.xs};
    border-bottom: 1px solid ${({ theme }) => theme.colors.border};
  }
`;

export const StyledGroup = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};

  ${COMPACT} {
    flex-direction: row;
    gap: ${({ theme }) => theme.spacing.xs};
  }
`;

export const StyledGroupLabel = styled.h2`
  margin: 0;
  padding: 0 ${({ theme }) => theme.spacing.sm};
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: ${({ theme }) => theme.colors.mutedText};

  ${COMPACT} {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
`;

export const StyledList = styled.ul`
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin: 0;
  padding: 0;
  list-style: none;

  ${COMPACT} {
    flex-direction: row;
    gap: ${({ theme }) => theme.spacing.xs};
  }
`;

export const StyledLink = styled(Link)<{ $active: boolean }>`
  display: flex;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.sm}`};
  font-size: 0.9375rem;
  font-weight: ${({ $active }) => ($active ? 600 : 500)};
  color: ${({ theme, $active }) => ($active ? theme.colors.text : theme.colors.mutedText)};
  background: ${({ theme, $active }) => ($active ? theme.colors.surface : 'transparent')};
  border-radius: ${({ theme }) => theme.spacing.sm};
  text-decoration: none;
  white-space: nowrap;
  transition:
    background-color 120ms ease,
    color 120ms ease;

  &:hover {
    color: ${({ theme }) => theme.colors.text};
    background: ${({ theme }) => theme.colors.surface};
  }

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }

  @media (prefers-reduced-motion: reduce) {
    transition: none;
  }
`;

export const StyledContent = styled.div`
  min-width: 0;
  max-width: 760px;
`;
