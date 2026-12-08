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

export const UserIcon = () => (
  <Base>
    <circle cx="12" cy="8" r="4" />
    <path d="M4 21a8 8 0 0 1 16 0" />
  </Base>
);

export const LockIcon = () => (
  <Base>
    <rect x="4" y="11" width="16" height="10" rx="2" />
    <path d="M8 11V7a4 4 0 0 1 8 0v4" />
  </Base>
);

export const EyeIcon = () => (
  <Base>
    <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
    <circle cx="12" cy="12" r="3" />
  </Base>
);

export const EyeOffIcon = () => (
  <Base>
    <path d="M3 3l18 18" />
    <path d="M10.6 5.1A10.7 10.7 0 0 1 12 5c6.5 0 10 7 10 7a17 17 0 0 1-3.2 4M6.3 6.3A17 17 0 0 0 2 12s3.5 7 10 7a10 10 0 0 0 4-.8M9.9 9.9a3 3 0 0 0 4.2 4.2" />
  </Base>
);

export const SearchIcon = () => (
  <Base>
    <circle cx="11" cy="11" r="7" />
    <path d="M21 21l-4.3-4.3" />
  </Base>
);

export const PlusIcon = () => (
  <Base>
    <path d="M12 5v14M5 12h14" />
  </Base>
);

export const PencilIcon = () => (
  <Base>
    <path d="M4 20h4L19 9a2.8 2.8 0 0 0-4-4L4 16v4z" />
    <path d="M13.5 6.5l4 4" />
  </Base>
);

export const CheckIcon = () => (
  <Base>
    <path d="M5 12.5l4.5 4.5L19 7.5" />
  </Base>
);
