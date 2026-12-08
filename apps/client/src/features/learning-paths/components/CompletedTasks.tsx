import type { TaskItem } from '../schemas/overviewSchemas';
import {
  StyledCompleted,
  StyledCompletedDate,
  StyledCompletedEmpty,
  StyledCompletedInfo,
  StyledCompletedList,
  StyledCompletedRow,
  StyledCompletedStatus,
  StyledCompletedTitle,
  StyledReviewButton,
} from './CompletedTasks.styles';
import { formatDate, taskStatusLabel } from './taskLabels';

export interface CompletedTasksProps {
  tasks: TaskItem[];
  onSelect?: (taskId: number) => void;
}

export const CompletedTasks = ({ tasks, onSelect }: CompletedTasksProps) => (
  <StyledCompleted aria-label="Completed tasks">
    <StyledCompletedTitle>Completed tasks</StyledCompletedTitle>
    {tasks.length === 0 ? (
      <StyledCompletedEmpty>No completed tasks yet.</StyledCompletedEmpty>
    ) : (
      <StyledCompletedList>
        {tasks.map((task) => {
          const date = formatDate(task.completed_at);
          return (
            <StyledCompletedRow key={task.id}>
              <StyledCompletedInfo>
                <strong>{task.concept.name}</strong>
                <StyledCompletedStatus>{taskStatusLabel('completed')}</StyledCompletedStatus>
                {date && <StyledCompletedDate>Completed on {date}</StyledCompletedDate>}
              </StyledCompletedInfo>
              <StyledReviewButton
                type="button"
                aria-label={`Review ${task.concept.name}`}
                onClick={() => onSelect?.(task.id)}
              >
                Review
              </StyledReviewButton>
            </StyledCompletedRow>
          );
        })}
      </StyledCompletedList>
    )}
  </StyledCompleted>
);
