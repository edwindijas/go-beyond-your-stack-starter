import type { ComponentType } from 'react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { QuizModal } from './QuizModal';
import { learningPathsKeys } from '../hooks/learningPathsKeys';

const question = {
  question: 'Which snippet declares a constant?',
  options: [
    { id: 'a', code: 'const x = 1;' },
    { id: 'b', code: 'let x = 1;' },
  ],
};

const withQuestion = (Story: ComponentType) => {
  const client = new QueryClient();
  client.setQueryData(learningPathsKeys.question(1, 2), question);
  return (
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <Story />
      </MemoryRouter>
    </QueryClientProvider>
  );
};

const meta = {
  title: 'Learning paths/QuizModal',
  component: QuizModal,
  args: {
    open: true,
    onClose: () => {},
    pathId: 1,
    taskId: 2,
    nextTaskId: 3,
    completed: false,
  },
  decorators: [withQuestion],
} satisfies Meta<typeof QuizModal>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Open: Story = {};
