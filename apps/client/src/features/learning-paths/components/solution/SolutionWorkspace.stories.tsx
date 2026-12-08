import type { Meta, StoryObj } from '@storybook/react-vite';
import { SolutionWorkspace } from './SolutionWorkspace';

const meta = {
  title: 'Learning paths/SolutionWorkspace',
  component: SolutionWorkspace,
  args: {
    pathId: 1,
    taskId: 1,
    completed: false,
    nextTaskId: 2,
    pathLanguage: 'go',
    definition: {
      title: 'Practise',
      type: 'code-writing',
      difficulty: 'basic',
      estimated_minutes: 20,
      description: '',
      question: '',
      expected_outcome: '',
      hints: [],
      tags: [],
      languages: ['python', 'go'],
      reference_language: 'python',
      has_choice_question: false,
    },
  },
} satisfies Meta<typeof SolutionWorkspace>;
export default meta;
type Story = StoryObj<typeof meta>;

export const CodeWriting: Story = {};
export const NoInterface: Story = {
  args: { definition: { ...meta.args.definition, type: 'exercise' } },
};
