import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import { makeProgress, makeTask } from '../../components/__tests__/testdata/tasks';
import type { TaskOverview } from '../../schemas/overviewSchemas';
import { TaskOverviewPage } from '../TaskOverviewPage';

vi.mock('../../api/learningPathsApi', () => ({
  learningPathsApi: { getTaskOverview: vi.fn(), getQuestion: vi.fn(), submitAnswer: vi.fn() },
}));
const api = vi.mocked(learningPathsApi);

const base = (over: Partial<TaskOverview> = {}): TaskOverview => ({
  task: makeTask(2, { status: 'current' }),
  detail: null,
  path: { id: 7, name: 'Go path' },
  progress: makeProgress(),
  current: makeTask(2, { status: 'current' }),
  previous_task_id: 1,
  next_task_id: 3,
  upcoming: [makeTask(3)],
  completed: [makeTask(1, { completed: true, status: 'completed' })],
  structure: [],
  ...over,
});

const renderPage = (url = '/learning-path/user/7/task/2') => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(
    [{ path: '/learning-path/user/:userPathId/task/:taskId', element: <TaskOverviewPage /> }],
    { initialEntries: [url] },
  );
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return router;
};

beforeEach(() => vi.resetAllMocks());

const question = {
  question: 'Which snippet loops?',
  options: [
    { id: 'a', code: 'for {}' },
    { id: 'b', code: 'while {}' },
  ],
};

describe('TaskOverviewPage', () => {
  it('shows loading then the lesson and progress summary', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    renderPage();
    expect(screen.getAllByTestId('skill-skeleton').length).toBeGreaterThan(0);
    expect(await screen.findByRole('region', { name: 'Lesson' })).toBeInTheDocument();
    expect(screen.getByText('Go path')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Back to Learning Paths/ })).toBeInTheDocument();
  });

  it('drops the lists, timeline, navigation and completion toggle', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    renderPage();
    await screen.findByRole('region', { name: 'Lesson' });
    expect(screen.queryByRole('region', { name: 'Current task' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Previous' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Next' })).not.toBeInTheDocument();
    expect(screen.queryByText('No completed tasks yet.')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Mark as/ })).not.toBeInTheDocument();
  });

  it('shows error with retry', async () => {
    api.getTaskOverview.mockRejectedValueOnce(new ApiError('boom', 500));
    renderPage();
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    api.getTaskOverview.mockResolvedValue(base());
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByRole('region', { name: 'Lesson' })).toBeInTheDocument();
  });

  it('shows not found with a listing link on 404', async () => {
    api.getTaskOverview.mockRejectedValue(new ApiError('nope', 404));
    renderPage();
    expect(await screen.findByText(/couldn't find that task/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Back to Learning Paths/ })).toHaveAttribute(
      'href',
      '/learning-paths',
    );
  });

  it('shows not found for a malformed id without calling the API', () => {
    renderPage('/learning-path/user/7/task/abc');
    expect(screen.getByText(/couldn't find that task/)).toBeInTheDocument();
    expect(api.getTaskOverview).not.toHaveBeenCalled();
  });

  it('opens the quiz from Submit Task and closes it without changes or navigation', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    api.getQuestion.mockResolvedValue(question);
    const router = renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Submit Task' }));
    expect(await screen.findByRole('dialog')).toBeInTheDocument();
    expect(await screen.findByText('Which snippet loops?')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Close' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(screen.getByRole('region', { name: 'Lesson' })).toBeInTheDocument();
    expect(api.submitAnswer).not.toHaveBeenCalled();
    expect(api.getTaskOverview).toHaveBeenCalledTimes(1);
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/2');
  });

  it('does not navigate after an incorrect verdict', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    api.getQuestion.mockResolvedValue(question);
    api.submitAnswer.mockResolvedValue({ correct: false, explanation: 'No.', task: null });
    const router = renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Submit Task' }));
    await userEvent.click(await screen.findByRole('radio', { name: 'Option b' }));
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
    expect(await screen.findByText('No.')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/2');
    expect(
      within(screen.getByRole('region', { name: 'Lesson' })).queryByText('Completed'),
    ).toBeNull();
  });

  it('shows the completed state from refreshed data after a correct verdict', async () => {
    const done = base({ task: makeTask(2, { completed: true, status: 'completed' }) });
    api.getTaskOverview.mockResolvedValueOnce(base()).mockResolvedValue(done);
    api.getQuestion.mockResolvedValue(question);
    api.submitAnswer.mockResolvedValue({ correct: true, explanation: 'Yes.', task: done });
    const router = renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Submit Task' }));
    await userEvent.click(await screen.findByRole('radio', { name: 'Option a' }));
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Close' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    const lesson = screen.getByRole('region', { name: 'Lesson' });
    await waitFor(() => expect(within(lesson).getByText('Completed')).toBeInTheDocument());
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/2');
  });
});
