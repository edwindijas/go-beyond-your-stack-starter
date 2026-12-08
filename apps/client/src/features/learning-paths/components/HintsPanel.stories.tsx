import type { Meta, StoryObj } from '@storybook/react-vite';
import { HintsPanel } from './HintsPanel';

const meta = {
  title: 'Learning paths/HintsPanel',
  component: HintsPanel,
  args: { hints: ['Think about scope.', 'Return a function.', 'Capture a variable.'] },
} satisfies Meta<typeof HintsPanel>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const NoHints: Story = { args: { hints: [] } };
