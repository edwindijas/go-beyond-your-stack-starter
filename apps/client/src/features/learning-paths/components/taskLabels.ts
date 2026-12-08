import type { TaskItem } from '../schemas/overviewSchemas';

const STATUS_LABELS: Record<TaskItem['status'], string> = {
  current: 'Current',
  completed: 'Completed',
  upcoming: 'Upcoming',
};

export const taskStatusLabel = (status: TaskItem['status']): string => STATUS_LABELS[status];

/** Difficulty of a task, falling back to the concept level when the task definition is missing. */
export const taskDifficulty = (item: TaskItem): string =>
  item.task?.difficulty ?? item.concept.level;

export const formatDate = (iso: string | null): string | null => {
  if (iso === null) {
    return null;
  }
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? null : date.toISOString().slice(0, 10);
};
