import type { Meta, StoryObj } from '@storybook/react-vite';
import { LearningProgress } from './LearningProgress';

const meta = {
  title: 'Learning paths/LearningProgress',
  component: LearningProgress,
} satisfies Meta<typeof LearningProgress>;

export default meta;
type Story = StoryObj<typeof meta>;

export const InProgress: Story = {
  args: {
    stage: 'intermediate',
    progress: {
      total_tasks: 4,
      completed_tasks: 1,
      remaining_tasks: 3,
      progress_percentage: 25,
      last_activity_at: '2025-01-02T10:00:00Z',
    },
  },
};

export const NotStarted: Story = {
  args: {
    stage: 'not_started',
    progress: {
      total_tasks: 0,
      completed_tasks: 0,
      remaining_tasks: 0,
      progress_percentage: 0,
      last_activity_at: null,
    },
  },
};
