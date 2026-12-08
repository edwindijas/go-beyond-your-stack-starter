import type { Meta, StoryObj } from '@storybook/react-vite';
import { TextField } from './TextField';

const meta = {
  title: 'Components/TextField',
  component: TextField,
  args: { label: 'Username' },
} satisfies Meta<typeof TextField>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const WithHint: Story = { args: { hint: 'Letters, digits, dots and hyphens.' } };
export const WithError: Story = { args: { error: 'Username is required', defaultValue: '' } };
export const Disabled: Story = { args: { disabled: true, defaultValue: 'ada@example.com' } };
