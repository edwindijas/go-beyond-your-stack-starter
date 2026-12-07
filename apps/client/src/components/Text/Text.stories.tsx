import type { Meta, StoryObj } from '@storybook/react-vite';
import { Text } from './Text';

const meta = {
  title: 'Components/Text',
  component: Text,
  args: { children: 'The quick brown fox' },
} satisfies Meta<typeof Text>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Heading: Story = { args: { variant: 'heading', as: 'h1' } };
export const Body: Story = { args: { variant: 'body' } };
export const Muted: Story = { args: { variant: 'muted' } };
