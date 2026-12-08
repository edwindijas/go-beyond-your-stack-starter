import type { Meta, StoryObj } from '@storybook/react-vite';
import { CompletedTasks } from './CompletedTasks';

const item = (id: number, completedAt: string | null) => ({
  id,
  position: id,
  status: 'completed' as const,
  completed: true,
  completed_at: completedAt,
  concept: {
    id: id * 10,
    name: `Concept ${id}`,
    description: 'Short description.',
    level: 'basic' as const,
    category: 'Syntax',
  },
  task: null,
});

const meta = {
  title: 'Learning paths/CompletedTasks',
  component: CompletedTasks,
  args: { tasks: [item(1, '2026-03-01T09:00:00Z'), item(2, null)] },
} satisfies Meta<typeof CompletedTasks>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Empty: Story = { args: { tasks: [] } };
