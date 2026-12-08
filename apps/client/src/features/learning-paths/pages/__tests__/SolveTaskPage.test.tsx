import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import { makeProgress, makeTask } from '../../components/__tests__/testdata/tasks';
import type { TaskOverview } from '../../schemas/overviewSchemas';
import { solveRoute } from '../../utils/paths';
import { SolveTaskPage } from '../SolveTaskPage';

vi.mock('../../api/learningPathsApi', () => ({
  learningPathsApi: { getTaskOverview: vi.fn(), getQuestion: vi.fn(), submitAnswer: vi.fn() },
}));
const api = vi.mocked(learningPathsApi);

const base = (over: Partial<TaskOverview> = {}): TaskOverview => ({
  task: makeTask(2, { status: 'current' }),
  detail: { description: 'Write a loop.', question: 'Which loops?', hints: ['Think for'] },
  path: { id: 7, name: 'Go path' },
  progress: makeProgress(),
  current: makeTask(2, { status: 'current' }),
  previous_task_id: 1,
  next_task_id: 3,
  upcoming: [],
  completed: [],
  structure: [],
  ...over,
});

const renderPage = (url = solveRoute(7, 2)) => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(
    [{ path: '/learning-path/user/:userPathId/task/:taskId/solve', element: <SolveTaskPage /> }],
    { initialEntries: [url] },
  );
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
};

beforeEach(() => vi.resetAllMocks());

describe('SolveTaskPage', () => {
  it('builds the solve route', () => {
    expect(solveRoute(7, 2)).toBe('/learning-path/user/7/task/2/solve');
  });

  it('shows description, hints, quiz and a link back to the lesson', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    api.getQuestion.mockResolvedValue({
      question: 'Which loops?',
      options: [{ id: 'a', code: 'for {}' }],
    });
    renderPage();
    expect(await screen.findByText('Write a loop.')).toBeInTheDocument();
    expect(screen.getByText('Think for')).toBeInTheDocument();
    expect(await screen.findByRole('button', { name: 'Submit Answer' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Back to lesson/ })).toHaveAttribute(
      'href',
      '/learning-path/user/7/task/2',
    );
  });

  it('shows the next task link when completed', async () => {
    api.getTaskOverview.mockResolvedValue(
      base({ task: makeTask(2, { completed: true, status: 'completed' }) }),
    );
    api.getQuestion.mockResolvedValue({
      question: 'Which loops?',
      options: [{ id: 'a', code: 'for {}' }],
    });
    renderPage();
    expect(await screen.findByRole('link', { name: 'Next task' })).toHaveAttribute(
      'href',
      '/learning-path/user/7/task/3',
    );
  });

  it('shows not found on 404 and for malformed ids', async () => {
    api.getTaskOverview.mockRejectedValue(new ApiError('nope', 404));
    renderPage();
    expect(await screen.findByText(/couldn't find that task/)).toBeInTheDocument();
  });

  it('does not call the API for a malformed id', () => {
    renderPage('/learning-path/user/7/task/abc/solve');
    expect(screen.getByText(/couldn't find that task/)).toBeInTheDocument();
    expect(api.getTaskOverview).not.toHaveBeenCalled();
  });

  it('shows an error with retry', async () => {
    api.getTaskOverview.mockRejectedValueOnce(new ApiError('boom', 500));
    renderPage();
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    api.getTaskOverview.mockResolvedValue(base());
    api.getQuestion.mockResolvedValue({ question: 'Q?', options: [{ id: 'a', code: 'x' }] });
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByText('Write a loop.')).toBeInTheDocument();
  });
});
