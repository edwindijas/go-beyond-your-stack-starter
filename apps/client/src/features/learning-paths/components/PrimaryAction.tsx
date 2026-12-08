import type { Overview } from '../schemas/overviewSchemas';
import {
  StyledAction,
  StyledCompleted,
  StyledPrimaryButton,
  StyledSecondaryButton,
} from './PrimaryAction.styles';

export interface PrimaryActionProps {
  action: Overview['action'];
  /** True while a start request is in flight. Disables every button. */
  pending?: boolean;
  /** Called for "Start Learning" and "Continue Learning". */
  onAction: () => void;
  /** Called for "Review completed concepts". */
  onReview: () => void;
}

export const PrimaryAction = ({
  action,
  pending = false,
  onAction,
  onReview,
}: PrimaryActionProps) => {
  if (action === 'completed') {
    return (
      <StyledAction>
        <StyledCompleted role="status">Learning Completed</StyledCompleted>
        <StyledSecondaryButton type="button" disabled={pending} onClick={onReview}>
          Review completed concepts
        </StyledSecondaryButton>
      </StyledAction>
    );
  }
  return (
    <StyledAction>
      <StyledPrimaryButton type="button" disabled={pending} aria-busy={pending} onClick={onAction}>
        {action === 'start' ? 'Start Learning' : 'Continue Learning'}
      </StyledPrimaryButton>
    </StyledAction>
  );
};
