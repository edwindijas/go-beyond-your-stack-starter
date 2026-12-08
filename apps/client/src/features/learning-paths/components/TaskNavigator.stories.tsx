import type { Meta, StoryObj } from '@storybook/react-vite';
import { TaskNavigator } from './TaskNavigator';

const meta = {
  title: 'Learning paths/TaskNavigator',
  component: TaskNavigator,
  args: {
    userPathId: 3,
    previous: { id: 11, title: 'Practise: Stacks', access: 'completed' },
    next: { id: 13, title: 'Practise: Heaps', access: 'current' },
    position: { index: 3, total: 12 },
  },
} satisfies Meta<typeof TaskNavigator>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const NextLocked: Story = {
  args: { next: { id: 13, title: null, access: 'locked' } },
};
export const First: Story = { args: { previous: null, position: { index: 1, total: 12 } } };
export const Last: Story = { args: { next: null, position: { index: 12, total: 12 } } };
