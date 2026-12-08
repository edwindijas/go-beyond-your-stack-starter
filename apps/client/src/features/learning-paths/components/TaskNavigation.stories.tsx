import type { Meta, StoryObj } from '@storybook/react-vite';
import { TaskNavigation } from './TaskNavigation';

const meta = {
  title: 'Learning paths/TaskNavigation',
  component: TaskNavigation,
  args: { previousTaskId: 1, nextTaskId: 3, currentLabel: 'Goroutines' },
} satisfies Meta<typeof TaskNavigation>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Middle: Story = {};
export const First: Story = { args: { previousTaskId: null } };
export const Last: Story = { args: { nextTaskId: null } };
