import type { Meta, StoryObj } from '@storybook/react-vite';
import { TaskStatusBadge } from './TaskStatusBadge';

const meta = {
  title: 'Learning paths/TaskStatusBadge',
  component: TaskStatusBadge,
} satisfies Meta<typeof TaskStatusBadge>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Current: Story = { args: { status: 'current' } };
export const Completed: Story = { args: { status: 'completed' } };
export const Upcoming: Story = { args: { status: 'upcoming' } };
