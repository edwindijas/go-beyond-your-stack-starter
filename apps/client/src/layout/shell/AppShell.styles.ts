import { Link } from 'react-router';
import styled from 'styled-components';
import { Sidebar } from '../sidebar';

const NARROW = '@media (max-width: 1023px)';
const REDUCED_MOTION = '@media (prefers-reduced-motion: reduce)';

export const StyledFrame = styled.div`
  display: grid;
  grid-template-columns: 248px 1fr;
  height: 100dvh;
  background: ${({ theme }) => theme.colors.background};
  color: ${({ theme }) => theme.colors.text};

  ${NARROW} {
    grid-template-columns: 1fr;
    grid-template-rows: auto 1fr;
  }
`;

export const StyledTopBar = styled.header`
  display: none;

  ${NARROW} {
    display: flex;
    align-items: center;
    gap: ${({ theme }) => theme.spacing.md};
    padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
    background: ${({ theme }) => theme.colors.surface};
    border-bottom: 1px solid ${({ theme }) => theme.colors.border};
  }
`;

export const StyledToggle = styled.button`
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: ${({ theme }) => theme.spacing.sm};
  background: transparent;
  color: ${({ theme }) => theme.colors.text};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
  cursor: pointer;

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }
`;

export const StyledTopBarBrand = styled(Link)`
  color: ${({ theme }) => theme.colors.text};
  font-size: 1.25rem;
  font-weight: 700;
  text-decoration: none;

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }
`;

export const StyledBackdrop = styled.div`
  display: none;

  ${NARROW} {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 10;
    background: ${({ theme }) => theme.colors.inverse};
    opacity: 0.4;
  }
`;

export const StyledDrawerSidebar = styled(Sidebar)<{ $open: boolean }>`
  ${NARROW} {
    position: fixed;
    top: 0;
    bottom: 0;
    left: 0;
    z-index: 20;
    width: min(248px, 85vw);
    transform: ${({ $open }) => ($open ? 'translateX(0)' : 'translateX(-100%)')};
    visibility: ${({ $open }) => ($open ? 'visible' : 'hidden')};
    transition:
      transform 200ms ease,
      visibility 200ms;
  }

  ${REDUCED_MOTION} {
    transition: none;
  }
`;

export const StyledContent = styled.main`
  min-width: 0;
  overflow-y: auto;
  padding: ${({ theme }) => theme.spacing.lg};
`;
