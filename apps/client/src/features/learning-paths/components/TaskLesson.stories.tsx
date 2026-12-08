import type { Meta, StoryObj } from '@storybook/react-vite';
import { MemoryRouter } from 'react-router';
import { TaskLesson } from './TaskLesson';

const task = {
  id: 2,
  position: 2,
  status: 'current' as const,
  completed: false,
  completed_at: null,
  concept: {
    id: 20,
    name: 'Goroutines',
    description: 'Run functions concurrently.',
    level: 'intermediate' as const,
    category: 'Concurrency',
  },
  task: {
    title: 'Spawn workers',
    difficulty: 'medium',
    estimated_minutes: 30,
    expected_outcome: 'You can start and wait for goroutines.',
    type: 'exercise',
  },
};

const meta = {
  title: 'Learning paths/TaskLesson',
  component: TaskLesson,
  decorators: [
    (Story) => (
      <MemoryRouter>
        <Story />
      </MemoryRouter>
    ),
  ],
  args: { task, userPathId: 1, nextTaskId: 3 },
} satisfies Meta<typeof TaskLesson>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Open: Story = {};
export const CompletedWithNext: Story = {
  args: { task: { ...task, status: 'completed', completed: true } },
};
export const CompletedLast: Story = {
  args: { task: { ...task, status: 'completed', completed: true }, nextTaskId: null },
};
