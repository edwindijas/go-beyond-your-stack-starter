import { StyledBackLink } from './LearningPathDetail.styles';
import { QueryError } from './QueryError';
import { SkillGridSkeleton } from './SkillGridSkeleton';
import { LISTING_ROUTE } from '../utils/paths';

export interface DetailStatusProps {
  isPending: boolean;
  isError: boolean;
  errorMessage?: string;
  onRetry: () => void;
}

/** Loading, error or not-found placeholder shared by the detail pages. */
export const DetailStatus = ({ isPending, isError, errorMessage, onRetry }: DetailStatusProps) => {
  if (isPending) {
    return <SkillGridSkeleton />;
  }
  if (isError) {
    return <QueryError message={errorMessage} onRetry={onRetry} />;
  }
  return (
    <>
      <p role="alert">We couldn&apos;t find that learning path.</p>
      <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
    </>
  );
};
