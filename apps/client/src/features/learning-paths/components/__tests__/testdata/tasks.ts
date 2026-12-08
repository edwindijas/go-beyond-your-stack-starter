import type { Progress, TaskItem } from '../../../schemas/overviewSchemas';

export const makeTask = (id: number, overrides: Partial<TaskItem> = {}): TaskItem => ({
  id,
  position: id,
  status: 'upcoming',
  completed: false,
  completed_at: null,
  concept: {
    id: id * 10,
    name: `Concept ${id}`,
    description: `Description ${id}`,
    level: 'basic',
    category: 'Syntax',
  },
  task: {
    title: `Task ${id}`,
    difficulty: 'easy',
    estimated_minutes: 20,
    expected_outcome: `Outcome ${id}`,
    type: 'exercise',
  },
  ...overrides,
});

export const makeProgress = (overrides: Partial<Progress> = {}): Progress => ({
  total_tasks: 4,
  completed_tasks: 1,
  remaining_tasks: 3,
  progress_percentage: 25,
  last_activity_at: '2026-03-02T10:00:00Z',
  ...overrides,
});
