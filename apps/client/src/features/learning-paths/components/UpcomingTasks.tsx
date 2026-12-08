import type { TaskItem } from '../schemas/overviewSchemas';
import {
  StyledUpcoming,
  StyledUpcomingButton,
  StyledUpcomingEmpty,
  StyledUpcomingList,
  StyledUpcomingMeta,
  StyledUpcomingName,
  StyledUpcomingTitle,
} from './UpcomingTasks.styles';
import { taskDifficulty, taskStatusLabel } from './taskLabels';

export interface UpcomingTasksProps {
  tasks: TaskItem[];
  onSelect?: (taskId: number) => void;
}

export const UpcomingTasks = ({ tasks, onSelect }: UpcomingTasksProps) => (
  <StyledUpcoming aria-label="Upcoming tasks">
    <StyledUpcomingTitle>Upcoming tasks</StyledUpcomingTitle>
    {tasks.length === 0 ? (
      <StyledUpcomingEmpty>No upcoming tasks.</StyledUpcomingEmpty>
    ) : (
      <StyledUpcomingList>
        {tasks.map((task) => (
          <li key={task.id}>
            <StyledUpcomingButton type="button" onClick={() => onSelect?.(task.id)}>
              <StyledUpcomingName>
                {task.position}. {task.concept.name}
              </StyledUpcomingName>
              <span>{task.concept.description}</span>
              <StyledUpcomingMeta>
                {taskDifficulty(task)} · {task.concept.category} · {taskStatusLabel(task.status)}
              </StyledUpcomingMeta>
            </StyledUpcomingButton>
          </li>
        ))}
      </StyledUpcomingList>
    )}
  </StyledUpcoming>
);
