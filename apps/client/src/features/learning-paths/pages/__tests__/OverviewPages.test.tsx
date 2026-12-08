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
  taskFixture,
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

describe('OverviewPage', () => {
  it('shows loading, then Continue Learning that navigates without starting', async () => {
    api.getOverview.mockResolvedValue(overviewFixture);
    const router = renderPages('/learning-path/user/4');
    await userEvent.click(await screen.findByRole('button', { name: 'Continue Learning' }));
    expect(router.state.location.pathname).toBe('/learning-path/user/4/task/7');
    expect(api.startPath).not.toHaveBeenCalled();
  });

  it('review opens the first task in order', async () => {
    api.getOverview.mockResolvedValue({
      ...overviewFixture,
      action: 'completed',
      next_task_id: null,
    });
    api.listTasks.mockResolvedValue([
      { ...taskFixture, id: 31 },
      { ...taskFixture, id: 32 },
    ]);
    const router = renderPages('/learning-path/user/4');
    await userEvent.click(await screen.findByRole('button', { name: 'Review completed concepts' }));
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/learning-path/user/4/task/31'),
    );
  });

  it('shows an error with retry', async () => {
    api.getOverview.mockRejectedValueOnce(new ApiError('boom', 500));
    renderPages('/learning-path/user/4');
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    api.getOverview.mockResolvedValue(overviewFixture);
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByRole('button', { name: 'Continue Learning' })).toBeInTheDocument();
  });

  it('shows not-found with a link to the listing on 404', async () => {
    api.getOverview.mockRejectedValue(new ApiError('nope', 404));
    renderPages('/learning-path/user/4');
    expect(await screen.findByText(/couldn't find that learning path/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Back to Learning Paths/ })).toHaveAttribute(
      'href',
      '/learning-paths',
    );
  });
});

describe('PreviewPage', () => {
  it('starts the path, then navigates to the next task', async () => {
    api.getPreview.mockResolvedValue(previewFixture);
    api.startPath.mockResolvedValue(startResultFixture);
    const router = renderPages('/learning-path/path/2');
    await userEvent.click(await screen.findByRole('button', { name: 'Start Learning' }));
    expect(api.startPath).toHaveBeenCalledWith(2);
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/learning-path/user/4/task/7'),
    );
  });

  it('navigates to the next task even when the refreshed path list has the new path', async () => {
    api.getPreview.mockResolvedValue(previewFixture);
    api.getOverview.mockResolvedValue(overviewFixture);
    api.listTasks.mockResolvedValue([]);
    api.startPath.mockResolvedValue(startResultFixture);
    const started = {
      id: 4,
      skill: { id: 2, name: 'Go', type: 'language' },
      completed: false,
      started_at: '2026-01-01T09:00:00Z',
      updated_at: '2026-01-01T09:00:00Z',
    };
    api.listUserPaths.mockResolvedValueOnce([]).mockResolvedValue([started]);
    const router = renderPages('/learning-path/path/2');
    await userEvent.click(await screen.findByRole('button', { name: 'Start Learning' }));
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/learning-path/user/4/task/7'),
    );
    expect(api.listUserPaths).toHaveBeenCalledTimes(2);
  });
  it('disables the button while pending', async () => {
    api.getPreview.mockResolvedValue(previewFixture);
    api.startPath.mockReturnValue(new Promise(() => undefined));
    renderPages('/learning-path/path/2');
    await userEvent.click(await screen.findByRole('button', { name: 'Start Learning' }));
    expect(screen.getByRole('button', { name: 'Start Learning' })).toBeDisabled();
  });

  it('shows an inline message and keeps the button enabled when start fails', async () => {
    api.getPreview.mockResolvedValue(previewFixture);
    api.startPath.mockRejectedValue(new ApiError('fail', 500));
    renderPages('/learning-path/path/2');
    await userEvent.click(await screen.findByRole('button', { name: 'Start Learning' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(/could not start/);
    expect(screen.getByRole('button', { name: 'Start Learning' })).toBeEnabled();
  });

  it('redirects to the overview of an existing path', async () => {
    api.getPreview.mockResolvedValue({ ...previewFixture, has_path: true });
    api.getOverview.mockResolvedValue(overviewFixture);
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
  });

  it('hides the start action when the gap is empty', async () => {
    api.getPreview.mockResolvedValue({
      ...previewFixture,
      gap: { ...previewFixture.gap, empty: true },
    });
    renderPages('/learning-path/path/2');
    expect(await screen.findByText(/no learning tasks are required/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Start Learning' })).not.toBeInTheDocument();
  });

  it('shows not-found for an invalid id', () => {
    renderPages('/learning-path/path/abc');
    expect(screen.getByText(/couldn't find that learning path/)).toBeInTheDocument();
  });
});
