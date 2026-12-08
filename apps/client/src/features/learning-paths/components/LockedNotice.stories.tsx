import type { Meta, StoryObj } from '@storybook/react-vite';
import { LockedNotice } from './LockedNotice';

const meta = {
  title: 'Learning paths/LockedNotice',
  component: LockedNotice,
  args: { userPathId: 3, currentTaskId: 12 },
} satisfies Meta<typeof LockedNotice>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const WithTaskName: Story = { args: { currentTaskName: 'Practise: Stacks' } };
