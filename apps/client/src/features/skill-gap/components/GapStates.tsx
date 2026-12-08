import { StyledRetryButton, StyledState, StyledStateTitle } from './GapStates.styles';

export type GapStatesProps =
  { state: 'loading' | 'empty' | 'no-target' } | { state: 'error'; onRetry: () => void };

export const GapStates = (props: GapStatesProps) => {
  switch (props.state) {
    case 'loading':
      return (
        <StyledState role="status" aria-live="polite">
          <StyledStateTitle>Analysing your skills…</StyledStateTitle>
        </StyledState>
      );
    case 'error':
      return (
        <StyledState $error role="alert">
          <StyledStateTitle>Could not load the gap analysis.</StyledStateTitle>
          <StyledRetryButton type="button" onClick={props.onRetry}>
            Retry
          </StyledRetryButton>
        </StyledState>
      );
    case 'empty':
      return (
        <StyledState role="status">
          <StyledStateTitle>No concepts to show for this skill.</StyledStateTitle>
        </StyledState>
      );
    case 'no-target':
      return (
        <StyledState role="status">
          <StyledStateTitle>Select a target skill to see your gap.</StyledStateTitle>
        </StyledState>
      );
  }
};
