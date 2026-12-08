import type { Meta, StoryObj } from '@storybook/react-vite';
import { TaskProgressSummary } from './TaskProgressSummary';

const base = {
  total_tasks: 4,
  completed_tasks: 1,
  remaining_tasks: 3,
  progress_percentage: 25,
  last_activity_at: '2026-03-02T10:00:00Z',
};

const meta = {
  title: 'Learning paths/TaskProgressSummary',
  component: TaskProgressSummary,
  args: { pathName: 'Go', progress: base },
} satisfies Meta<typeof TaskProgressSummary>;

export default meta;
type Story = StoryObj<typeof meta>;

export const InProgress: Story = {};
export const Completed: Story = {
  args: {
    progress: { ...base, completed_tasks: 4, remaining_tasks: 0, progress_percentage: 100 },
  },
};
export const Empty: Story = {
  args: {
    progress: {
      total_tasks: 0,
      completed_tasks: 0,
      remaining_tasks: 0,
      progress_percentage: 0,
      last_activity_at: null,
    },
  },
};
