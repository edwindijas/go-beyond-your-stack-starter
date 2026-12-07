import { StyledErrorBlock, StyledErrorText, StyledRetryButton } from './QueryError.styles';

export interface QueryErrorProps {
  message?: string;
  onRetry: () => void;
}

export const QueryError = ({ message, onRetry }: QueryErrorProps) => (
  <StyledErrorBlock>
    <StyledErrorText role="alert">
      {message || 'Something went wrong. Please try again.'}
    </StyledErrorText>
    <StyledRetryButton type="button" onClick={onRetry}>
      Retry
    </StyledRetryButton>
  </StyledErrorBlock>
);
