import {
  StyledError,
  StyledErrorText,
  StyledRetry,
  StyledSkeleton,
  StyledSkeletonRow,
  StyledSkeletonStack,
} from './DashboardState.styles';

/** Placeholder with the shape of the dashboard while it loads. */
export const DashboardSkeleton = () => (
  <StyledSkeletonStack role="status" aria-busy="true" aria-label="Loading your dashboard">
    <StyledSkeleton $height="56px" data-testid="dashboard-skeleton" />
    <StyledSkeletonRow>
      {[0, 1, 2, 3].map((n) => (
        <StyledSkeleton key={n} $height="88px" data-testid="dashboard-skeleton" />
      ))}
    </StyledSkeletonRow>
    <StyledSkeleton $height="200px" data-testid="dashboard-skeleton" />
    <StyledSkeletonRow>
      {[0, 1, 2].map((n) => (
        <StyledSkeleton key={n} $height="220px" data-testid="dashboard-skeleton" />
      ))}
    </StyledSkeletonRow>
  </StyledSkeletonStack>
);

export interface DashboardErrorProps {
  message?: string;
  onRetry: () => void;
}

export const DashboardError = ({ message, onRetry }: DashboardErrorProps) => (
  <StyledError>
    <StyledErrorText role="alert">
      {message || 'We could not load your dashboard. Please try again.'}
    </StyledErrorText>
    <StyledRetry type="button" onClick={onRetry}>
      Retry
    </StyledRetry>
  </StyledError>
);
