import type { Meta, StoryObj } from '@storybook/react-vite';
import { CurrentTaskCard } from './CurrentTaskCard';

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
  title: 'Learning paths/CurrentTaskCard',
  component: CurrentTaskCard,
  args: { task, hasCompletedTasks: false },
} satisfies Meta<typeof CurrentTaskCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Start: Story = {};
export const Continue: Story = { args: { hasCompletedTasks: true } };
export const WithoutDefinition: Story = { args: { task: { ...task, task: null } } };
