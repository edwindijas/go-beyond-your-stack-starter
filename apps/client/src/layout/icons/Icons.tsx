import type { ReactNode } from 'react';
import { StyledIcon } from './Icon.styles';

const Base = ({ children }: { children: ReactNode }) => (
  <StyledIcon viewBox="0 0 24 24" aria-hidden="true" focusable="false">
    {children}
  </StyledIcon>
);

export const OverviewIcon = () => (
  <Base>
    <rect x="3" y="3" width="7" height="7" rx="1" />
    <rect x="14" y="3" width="7" height="7" rx="1" />
    <rect x="3" y="14" width="7" height="7" rx="1" />
    <rect x="14" y="14" width="7" height="7" rx="1" />
  </Base>
);

export const SkillsIcon = () => (
  <Base>
    <path d="M12 3l2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 17l-5.4 2.9 1-6.1-4.4-4.3 6.1-.9z" />
  </Base>
);

export const PathsIcon = () => (
  <Base>
    <circle cx="6" cy="19" r="2" />
    <circle cx="18" cy="5" r="2" />
    <path d="M8 19h8a3 3 0 0 0 0-6H8a3 3 0 0 1 0-6h8" />
  </Base>
);

export const AssessmentsIcon = () => (
  <Base>
    <rect x="5" y="4" width="14" height="17" rx="2" />
    <path d="M9 4V3h6v1M9 12l2 2 4-4" />
  </Base>
);

export const ProgressIcon = () => (
  <Base>
    <path d="M3 3v18h18" />
    <path d="M7 15l4-4 3 3 5-6" />
  </Base>
);

export const ChevronIcon = () => (
  <Base>
    <path d="M6 9l6 6 6-6" />
  </Base>
);

export const MenuIcon = () => (
  <Base>
    <path d="M4 6h16M4 12h16M4 18h16" />
  </Base>
);
