import type { Meta, StoryObj } from '@storybook/react-vite';
import { LessonHeader } from './LessonHeader';

const meta = {
  title: 'Learning paths/LessonHeader',
  component: LessonHeader,
  args: {
    userPathId: 3,
    pathName: 'Learn Go',
    conceptName: 'Memory Management',
    conceptDescription: 'How programs allocate and release memory.',
    level: 'advanced',
    estimatedMinutes: 35,
    completed: false,
  },
} satisfies Meta<typeof LessonHeader>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Completed: Story = { args: { completed: true } };
