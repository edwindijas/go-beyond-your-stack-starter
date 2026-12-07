import type { Meta, StoryObj } from '@storybook/react-vite';
import { Text } from '../Text';
import { Card } from './Card';

const meta = {
  title: 'Components/Card',
  component: Card,
} satisfies Meta<typeof Card>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: (args) => (
    <Card {...args}>
      <Text variant="heading" as="h2">
        Card title
      </Text>
      <Text variant="muted">Supporting text inside a card.</Text>
    </Card>
  ),
};
