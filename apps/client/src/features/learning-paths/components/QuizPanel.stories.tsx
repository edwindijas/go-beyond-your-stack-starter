import type { ComponentType } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { QuizPanel } from './QuizPanel';
import { learningPathsKeys } from '../hooks/learningPathsKeys';

const question = {
  question: 'Which snippet declares a constant?',
  options: [
    { id: 'a', code: 'const x = 1;' },
    { id: 'b', code: 'let x = 1;' },
    { id: 'c', code: 'var x = 1;' },
  ],
};

const withQuestion = (Story: ComponentType) => {
  const client = new QueryClient();
  client.setQueryData(learningPathsKeys.question(1, 2), question);
  return (
    <QueryClientProvider client={client}>
      <Story />
    </QueryClientProvider>
  );
};

const meta = {
  title: 'Learning paths/QuizPanel',
  component: QuizPanel,
  args: { pathId: 1, taskId: 2, nextTaskId: 3, completed: false },
  decorators: [withQuestion],
} satisfies Meta<typeof QuizPanel>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Answering: Story = {};
export const Completed: Story = { args: { completed: true } };
export const CompletedLastTask: Story = { args: { completed: true, nextTaskId: null } };
