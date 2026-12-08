import type { TaskItem } from '../schemas/overviewSchemas';
import {
  StyledActionButton,
  StyledCurrentCard,
  StyledCurrentTag,
  StyledCurrentText,
  StyledCurrentTitle,
  StyledMeta,
} from './CurrentTaskCard.styles';
import { taskDifficulty, taskStatusLabel } from './taskLabels';

export interface CurrentTaskCardProps {
  task: TaskItem;
  /** True when the path has at least one completed task. Selects "Continue Task". */
  hasCompletedTasks: boolean;
  onAction?: (taskId: number) => void;
}

export const CurrentTaskCard = ({ task, hasCompletedTasks, onAction }: CurrentTaskCardProps) => {
  const label = hasCompletedTasks ? 'Continue Task' : 'Start Task';
  return (
    <StyledCurrentCard aria-label="Current task" data-current="true">
      <StyledCurrentTag>Current task</StyledCurrentTag>
      <StyledCurrentTitle>{task.concept.name}</StyledCurrentTitle>
      <StyledCurrentText>{task.concept.description}</StyledCurrentText>
      <StyledMeta>
        <div>
          <dt>Difficulty</dt>
          <dd>{taskDifficulty(task)}</dd>
        </div>
        <div>
          <dt>Category</dt>
          <dd>{task.concept.category}</dd>
        </div>
        <div>
          <dt>Status</dt>
          <dd>{taskStatusLabel(task.status)}</dd>
        </div>
      </StyledMeta>
      {task.task && (
        <StyledCurrentText>Expected outcome: {task.task.expected_outcome}</StyledCurrentText>
      )}
      <StyledActionButton type="button" onClick={() => onAction?.(task.id)}>
        {label}
      </StyledActionButton>
    </StyledCurrentCard>
  );
};
