import type { TaskNeighbour } from '../schemas/taskSchemas';
import {
  StyledDirection,
  StyledLocked,
  StyledNeighbourLink,
  StyledNeighbour,
  StyledPosition,
  StyledTaskNavigator,
} from './TaskNavigator.styles';

export interface TaskNavigatorProps {
  userPathId: number;
  previous: TaskNeighbour | null;
  next: TaskNeighbour | null;
  position: { index: number; total: number };
}

const taskHref = (userPathId: number, id: number) => `/learning-path/user/${userPathId}/task/${id}`;

export const TaskNavigator = ({ userPathId, previous, next, position }: TaskNavigatorProps) => (
  <StyledTaskNavigator aria-label="Task navigation">
    {previous && (
      <StyledNeighbour $align="start">
        <StyledDirection>Previous</StyledDirection>
        <StyledNeighbourLink to={taskHref(userPathId, previous.id)}>
          {previous.title ?? 'Previous task'}
        </StyledNeighbourLink>
      </StyledNeighbour>
    )}
    <StyledPosition aria-label={`Current task: task ${position.index} of ${position.total}`}>
      Task {position.index} of {position.total}
    </StyledPosition>
    {next && (
      <StyledNeighbour $align="end">
        <StyledDirection>Next</StyledDirection>
        {next.access === 'locked' ? (
          <StyledLocked>
            <span aria-hidden="true">🔒 </span>
            Locked
          </StyledLocked>
        ) : (
          <StyledNeighbourLink to={taskHref(userPathId, next.id)}>
            {next.title ?? 'Next task'}
          </StyledNeighbourLink>
        )}
      </StyledNeighbour>
    )}
  </StyledTaskNavigator>
);
