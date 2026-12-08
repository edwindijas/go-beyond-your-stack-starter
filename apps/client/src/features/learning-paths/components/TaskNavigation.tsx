import { StyledNav, StyledNavButton, StyledNavCurrent } from './TaskNavigation.styles';

export interface TaskNavigationProps {
  previousTaskId: number | null;
  nextTaskId: number | null;
  /** Label for the current task, for example its concept name. */
  currentLabel: string;
  onNavigate?: (taskId: number) => void;
}

export const TaskNavigation = ({
  previousTaskId,
  nextTaskId,
  currentLabel,
  onNavigate,
}: TaskNavigationProps) => (
  <StyledNav aria-label="Task navigation">
    <StyledNavButton
      type="button"
      disabled={previousTaskId === null}
      onClick={() => previousTaskId !== null && onNavigate?.(previousTaskId)}
    >
      Previous
    </StyledNavButton>
    <StyledNavCurrent aria-current="step">{currentLabel}</StyledNavCurrent>
    <StyledNavButton
      type="button"
      disabled={nextTaskId === null}
      onClick={() => nextTaskId !== null && onNavigate?.(nextTaskId)}
    >
      Next
    </StyledNavButton>
  </StyledNav>
);
