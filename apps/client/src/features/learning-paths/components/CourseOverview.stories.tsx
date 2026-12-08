import type { Meta, StoryObj } from '@storybook/react-vite';
import { CourseOverview } from './CourseOverview';

const meta = {
  title: 'Learning paths/CourseOverview',
  component: CourseOverview,
} satisfies Meta<typeof CourseOverview>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    targetSkill: 'Go',
    course: {
      name: 'Learn Go',
      description: 'Learn Go through 4 tasks covering 3 concepts.',
      language: 'go',
      difficulty: 'intermediate',
      scope: { tasks: 4, concepts: 3, estimated_minutes: 90 },
    },
  },
};
