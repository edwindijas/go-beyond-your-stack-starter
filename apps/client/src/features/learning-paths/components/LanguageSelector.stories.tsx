import type { Meta, StoryObj } from '@storybook/react-vite';
import { LanguageSelector } from './LanguageSelector';

const meta = {
  title: 'Learning paths/LanguageSelector',
  component: LanguageSelector,
  args: { languages: ['python', 'java', 'go'], value: 'python', onChange: () => {} },
} satisfies Meta<typeof LanguageSelector>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Disabled: Story = { args: { disabled: true } };
