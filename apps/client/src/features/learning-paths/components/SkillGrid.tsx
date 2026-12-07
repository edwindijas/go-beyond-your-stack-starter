import type { ReactNode } from 'react';
import { StyledEmpty, StyledGrid, StyledSection, StyledSectionTitle } from './SkillGrid.styles';

export interface SkillGridProps {
  title: string;
  /** Shown instead of the grid when there are no cards. */
  emptyMessage?: string;
  children?: ReactNode;
  isEmpty?: boolean;
}

/** A titled section holding a responsive grid of skill cards. */
export const SkillGrid = ({ title, emptyMessage, children, isEmpty = false }: SkillGridProps) => {
  const headingId = `section-${title.toLowerCase().replace(/\s+/g, '-')}`;
  return (
    <StyledSection aria-labelledby={headingId}>
      <StyledSectionTitle id={headingId}>{title}</StyledSectionTitle>
      {isEmpty ? <StyledEmpty>{emptyMessage}</StyledEmpty> : <StyledGrid>{children}</StyledGrid>}
    </StyledSection>
  );
};
