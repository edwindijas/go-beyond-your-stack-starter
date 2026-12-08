import type { ReactNode } from 'react';
import { StyledActionLink } from './ActionLink.styles';

export interface ActionLinkProps {
  to: string;
  children: ReactNode;
  variant?: 'primary' | 'secondary';
}

/** A navigation link that looks like a button. */
export const ActionLink = ({ to, children, variant = 'primary' }: ActionLinkProps) => (
  <StyledActionLink to={to} $variant={variant}>
    {children}
  </StyledActionLink>
);
