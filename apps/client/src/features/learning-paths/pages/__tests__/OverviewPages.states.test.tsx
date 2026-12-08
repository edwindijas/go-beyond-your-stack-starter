import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import type { Overview } from '../../schemas/overviewSchemas';
import {
  overviewFixture,
  startResultFixture,
} from '../../schemas/__tests__/testdata/overviewFixtures';
import { OverviewPage } from '../OverviewPage';
import { PreviewPage } from '../PreviewPage';

vi.mock('../../api/learningPathsApi', () => ({
  learningPathsApi: {
    getOverview: vi.fn(),
    getPreview: vi.fn(),
    startPath: vi.fn(),
    listUserPaths: vi.fn(),
    listTasks: vi.fn(),
  },
}));

const api = vi.mocked(learningPathsApi);

const previewFixture: Overview = {
  ...overviewFixture,
  path: null,
  action: 'start',
  stage: 'not_started',
  next_task_id: null,
  has_path: false,
};

const renderPages = (url: string) => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(
    [
      { path: 'learning-path/path/:skillId', element: <PreviewPage /> },
      { path: 'learning-path/user/:userPathId', element: <OverviewPage /> },
      { path: 'learning-path/user/:userPathId/task/:taskId', element: <p>task page</p> },
    ],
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

beforeEach(() => {
  vi.resetAllMocks();
  api.listUserPaths.mockResolvedValue([]);
});

describe('OverviewPage states', () => {
  it('shows a skeleton while loading', async () => {
    api.getOverview.mockReturnValue(new Promise(() => undefined));
    renderPages('/learning-path/user/4');
    expect(await screen.findAllByTestId('skill-skeleton')).not.toHaveLength(0);
  });

  it('shows not-found for an invalid id without calling the API', () => {
    renderPages('/learning-path/user/abc');
    expect(screen.getByText(/couldn't find that learning path/)).toBeInTheDocument();
    expect(api.getOverview).not.toHaveBeenCalled();
  });

  it('shows Learning Completed with the review action and no start request', async () => {
    api.getOverview.mockResolvedValue({
      ...overviewFixture,
      action: 'completed',
      stage: 'completed',
      next_task_id: null,
    });
    renderPages('/learning-path/user/4');
    expect(await screen.findByText('Learning Completed')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Review completed concepts' })).toBeEnabled();
    expect(api.startPath).not.toHaveBeenCalled();
  });

  it('shows a message when review finds no tasks', async () => {
    api.getOverview.mockResolvedValue({ ...overviewFixture, action: 'completed' });
    api.listTasks.mockResolvedValue([]);
    const router = renderPages('/learning-path/user/4');
    await userEvent.click(await screen.findByRole('button', { name: 'Review completed concepts' }));
    expect(await screen.findByText(/no tasks to review/)).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/learning-path/user/4');
  });

  it('shows a message when loading tasks for review fails', async () => {
    api.getOverview.mockResolvedValue({ ...overviewFixture, action: 'completed' });
    api.listTasks.mockRejectedValue(new ApiError('boom', 500));
    renderPages('/learning-path/user/4');
    await userEvent.click(await screen.findByRole('button', { name: 'Review completed concepts' }));
    expect(await screen.findByText(/could not load the tasks/)).toBeInTheDocument();
  });
});

describe('PreviewPage states', () => {
  it('shows a skeleton while loading', async () => {
    api.getPreview.mockReturnValue(new Promise(() => undefined));
    renderPages('/learning-path/path/2');
    expect(await screen.findAllByTestId('skill-skeleton')).not.toHaveLength(0);
  });

  it('shows an error with retry', async () => {
    api.getPreview.mockRejectedValueOnce(new ApiError('boom', 500));
    renderPages('/learning-path/path/2');
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    api.getPreview.mockResolvedValue(previewFixture);
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByRole('button', { name: 'Start Learning' })).toBeInTheDocument();
  });

  it('shows not-found on 404', async () => {
    api.getPreview.mockRejectedValue(new ApiError('nope', 404));
    renderPages('/learning-path/path/2');
    expect(await screen.findByText(/couldn't find that learning path/)).toBeInTheDocument();
  });

  it('does not create a path when redirecting to an existing one', async () => {
    api.getOverview.mockResolvedValue(overviewFixture);
    api.getPreview.mockResolvedValue(previewFixture);
    api.listUserPaths.mockResolvedValue([
      {
        id: 4,
        skill: { id: 2, name: 'Go', type: 'language' },
        completed: false,
        started_at: '2026-01-01T00:00:00Z',
        updated_at: '2026-01-01T00:00:00Z',
      },
    ]);
    const router = renderPages('/learning-path/path/2');
    await waitFor(() => expect(router.state.location.pathname).toBe('/learning-path/user/4'));
    expect(api.startPath).not.toHaveBeenCalled();
  });

  it('opens the overview when start returns no next task', async () => {
    api.getPreview.mockResolvedValue(previewFixture);
    api.getOverview.mockResolvedValue(overviewFixture);
    api.startPath.mockResolvedValue({ ...startResultFixture, next_task_id: null });
    const router = renderPages('/learning-path/path/2');
    await userEvent.click(await screen.findByRole('button', { name: 'Start Learning' }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/learning-path/user/4'));
  });

  it('retries the start after a failure', async () => {
    api.getPreview.mockResolvedValue(previewFixture);
    api.startPath.mockRejectedValueOnce(new ApiError('fail', 500));
    api.startPath.mockResolvedValue(startResultFixture);
    const router = renderPages('/learning-path/path/2');
    await userEvent.click(await screen.findByRole('button', { name: 'Start Learning' }));
    await screen.findByRole('alert');
    await userEvent.click(screen.getByRole('button', { name: 'Start Learning' }));
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/learning-path/user/4/task/7'),
    );
    expect(api.startPath).toHaveBeenCalledTimes(2);
  });
});
