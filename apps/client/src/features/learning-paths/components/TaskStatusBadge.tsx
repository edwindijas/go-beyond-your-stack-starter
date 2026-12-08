import type { TaskItem } from '../schemas/overviewSchemas';
import { StyledBadge } from './TaskStatusBadge.styles';

export type TaskStatus = TaskItem['status'];

export interface TaskStatusBadgeProps {
  status: TaskStatus;
}

const LABELS: Record<TaskStatus, string> = {
  current: 'Current',
  completed: 'Completed',
  upcoming: 'Upcoming',
};

export const TaskStatusBadge = ({ status }: TaskStatusBadgeProps) => (
  <StyledBadge $status={status} data-status={status}>
    {LABELS[status]}
  </StyledBadge>
);
