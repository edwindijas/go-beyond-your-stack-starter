import type { Meta, StoryObj } from '@storybook/react-vite';
import { LearningPathHeader } from './LearningPathHeader';

const meta = {
  title: 'Learning paths/LearningPathHeader',
  component: LearningPathHeader,
} satisfies Meta<typeof LearningPathHeader>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    targetSkill: 'Go',
    course: {
      name: 'Learn Go',
      description: 'A path.',
      language: 'go',
      difficulty: 'basic',
      scope: { tasks: 4, concepts: 3, estimated_minutes: 90 },
    },
  },
};
