import type { Meta, StoryObj } from '@storybook/react-vite';
import { LearningPathTimeline } from './LearningPathTimeline';

const meta = {
  title: 'Learning paths/LearningPathTimeline',
  component: LearningPathTimeline,
  args: {
    structure: [
      {
        category: 'Syntax',
        level: 'basic' as const,
        total: 2,
        completed: 2,
        concepts: [
          { id: 1, name: 'Variables', completed: true },
          { id: 2, name: 'Loops', completed: true },
        ],
      },
      {
        category: 'Concurrency',
        level: 'intermediate' as const,
        total: 2,
        completed: 1,
        concepts: [
          { id: 3, name: 'Goroutines', completed: true },
          { id: 4, name: 'Channels', completed: false },
        ],
      },
    ],
  },
} satisfies Meta<typeof LearningPathTimeline>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Empty: Story = { args: { structure: [] } };
