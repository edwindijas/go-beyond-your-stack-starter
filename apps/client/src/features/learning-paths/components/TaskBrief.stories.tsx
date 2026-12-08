import type { Meta, StoryObj } from '@storybook/react-vite';
import { TaskBrief } from './TaskBrief';

const meta = {
  title: 'Learning paths/TaskBrief',
  component: TaskBrief,
  args: {
    conceptName: 'Closures',
    conceptDescription: 'A function that keeps access to variables of its defining scope.',
    definition: {
      title: 'Counter factory',
      type: 'code',
      difficulty: 'basic',
      estimated_minutes: 15,
      description: 'Write a function that returns a counter.',
      question: 'How do you build a counter without global state?',
      expected_outcome: 'Each counter keeps its own count.',
      hints: [],
      tags: ['functions', 'scope'],
      languages: ['go'],
      reference_language: 'go',
      has_choice_question: false,
    },
  },
} satisfies Meta<typeof TaskBrief>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const NoDefinition: Story = { args: { definition: null } };
