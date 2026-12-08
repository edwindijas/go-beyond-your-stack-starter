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
import { TaskOverviewPage } from '../TaskOverviewPage';

vi.mock('../../api/learningPathsApi', () => ({
  learningPathsApi: { getTaskOverview: vi.fn(), setTaskCompleted: vi.fn() },
}));
const api = vi.mocked(learningPathsApi);

const base = (over: Partial<TaskOverview> = {}): TaskOverview => ({
  task: makeTask(2, { status: 'current' }),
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

describe('TaskOverviewPage', () => {
  it('shows loading then content', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    renderPage();
    expect(screen.getAllByTestId('skill-skeleton').length).toBeGreaterThan(0);
    expect(await screen.findByRole('region', { name: 'Current task' })).toBeInTheDocument();
    expect(screen.getByText('Go path')).toBeInTheDocument();
  });

  it('shows error with retry', async () => {
    api.getTaskOverview.mockRejectedValueOnce(new ApiError('boom', 500));
    renderPage();
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    api.getTaskOverview.mockResolvedValue(base());
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByRole('region', { name: 'Current task' })).toBeInTheDocument();
  });

  it('shows not found with a listing link on 404 and on a bad id', async () => {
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

  it('omits the current task card when every task is completed', async () => {
    api.getTaskOverview.mockResolvedValue(
      base({
        current: null,
        next_task_id: null,
        upcoming: [],
        progress: makeProgress({
          total_tasks: 2,
          completed_tasks: 2,
          remaining_tasks: 0,
          progress_percentage: 100,
        }),
      }),
    );
    renderPage();
    expect(await screen.findByText(/completed every task/)).toBeInTheDocument();
    expect(screen.queryByRole('region', { name: 'Current task' })).not.toBeInTheDocument();
  });

  it('omits the card even if a stale current task is present', async () => {
    api.getTaskOverview.mockResolvedValue(
      base({
        progress: makeProgress({ total_tasks: 2, completed_tasks: 2, remaining_tasks: 0 }),
      }),
    );
    renderPage();
    await screen.findByText(/completed every task/);
    expect(screen.queryByRole('region', { name: 'Current task' })).not.toBeInTheDocument();
  });

  it('shows an empty state when the path has no tasks', async () => {
    api.getTaskOverview.mockResolvedValue(
      base({
        current: null,
        upcoming: [],
        completed: [],
        progress: makeProgress({
          total_tasks: 0,
          completed_tasks: 0,
          remaining_tasks: 0,
          progress_percentage: 0,
          last_activity_at: null,
        }),
      }),
    );
    renderPage();
    expect(await screen.findAllByText('This path has no tasks yet.')).not.toHaveLength(0);
    expect(screen.queryByRole('region', { name: 'Current task' })).not.toBeInTheDocument();
  });

  it('navigates when selecting an upcoming task, review and next', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    const router = renderPage();
    await userEvent.click(await screen.findByRole('button', { name: /Concept 3/ }));
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/3');
  });

  it('navigates with Previous, Next and a completed task Review', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    const router = renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Previous' }));
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/1');
    await userEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/3');
    await userEvent.click(screen.getByRole('button', { name: 'Review Concept 1' }));
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/1');
  });

  it('disables Previous and Next at the ends of the path', async () => {
    api.getTaskOverview.mockResolvedValue(base({ previous_task_id: null, next_task_id: null }));
    renderPage();
    expect(await screen.findByRole('button', { name: 'Previous' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled();
  });

  it('shows empty upcoming and completed lists', async () => {
    api.getTaskOverview.mockResolvedValue(base({ upcoming: [], completed: [] }));
    renderPage();
    expect(await screen.findByText('No completed tasks yet.')).toBeInTheDocument();
  });

  it('marks the viewed task completed', async () => {
    api.getTaskOverview.mockResolvedValue(base());
    api.setTaskCompleted.mockResolvedValue(base());
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Mark as completed' }));
    expect(api.setTaskCompleted).toHaveBeenCalledWith(7, 2, true);
  });
});
