import { StyledGrid, StyledSkeletonCard } from './SkillGrid.styles';

const PLACEHOLDERS = [0, 1, 2, 3];

export const SkillGridSkeleton = () => (
  <StyledGrid role="status" aria-busy="true" aria-label="Loading learning paths">
    {PLACEHOLDERS.map((n) => (
      <StyledSkeletonCard key={n} data-testid="skill-skeleton" />
    ))}
  </StyledGrid>
);
