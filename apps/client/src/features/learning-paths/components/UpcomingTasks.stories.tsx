import type { Meta, StoryObj } from '@storybook/react-vite';
import { UpcomingTasks } from './UpcomingTasks';

const item = (id: number) => ({
  id,
  position: id,
  status: 'upcoming' as const,
  completed: false,
  completed_at: null,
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
  title: 'Learning paths/UpcomingTasks',
  component: UpcomingTasks,
  args: { tasks: [item(3), item(4)] },
} satisfies Meta<typeof UpcomingTasks>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Empty: Story = { args: { tasks: [] } };
