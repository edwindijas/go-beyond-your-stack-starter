import type { Meta, StoryObj } from '@storybook/react-vite';
import { fn } from 'storybook/test';
import { PrimaryAction } from './PrimaryAction';

const meta = {
  title: 'Learning paths/PrimaryAction',
  component: PrimaryAction,
  args: { onAction: fn(), onReview: fn() },
} satisfies Meta<typeof PrimaryAction>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Start: Story = { args: { action: 'start' } };
export const Pending: Story = { args: { action: 'start', pending: true } };
export const Continue: Story = { args: { action: 'continue' } };
export const Completed: Story = { args: { action: 'completed' } };
