import styled from 'styled-components';

const DESKTOP = '@media (min-width: 1024px)';
const REDUCED_MOTION = '@media (prefers-reduced-motion: reduce)';

/** Closes the mobile drawer. It does not exist on desktop. */
export const StyledBackdrop = styled.div`
  position: fixed;
  inset: 0;
  z-index: 30;
  background: ${({ theme }) => theme.colors.overlay};
  ${DESKTOP} {
    display: none;
  }
`;

/**
 * Desktop: a sticky column that fills the viewport beside the content.
 * Mobile: a drawer from the right edge.
 */
export const StyledDock = styled.aside<{ $open: boolean }>`
  min-width: 0;
  ${({ $open }) => ($open ? '' : 'display: none;')}

  @media (max-width: 1023px) {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    z-index: 40;
    display: block;
    width: min(420px, 100vw);
    padding: ${({ theme }) => theme.spacing.sm};
    background: ${({ theme }) => theme.colors.surface};
    transform: ${({ $open }) => ($open ? 'translateX(0)' : 'translateX(100%)')};
    visibility: ${({ $open }) => ($open ? 'visible' : 'hidden')};
    transition:
      transform 200ms ease,
      visibility 200ms;
  }
  ${REDUCED_MOTION} {
    transition: none;
  }
  ${DESKTOP} {
    position: sticky;
    top: 0;
    align-self: start;
    height: calc(100dvh - 48px);
  }
`;
