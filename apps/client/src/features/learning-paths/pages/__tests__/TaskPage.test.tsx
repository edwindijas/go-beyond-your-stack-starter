import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import { SolveRedirect } from '../SolveRedirect';
import { TaskPage } from '../TaskPage';
import { makeWorkspaceOverview } from './testdata/taskOverview';

vi.mock('../../api/learningPathsApi', () => ({
  learningPathsApi: {
    getTaskWorkspaceOverview: vi.fn(),
    getLatestSubmission: vi.fn(),
    getQuestion: vi.fn(),
    submitAnswer: vi.fn(),
    submitCode: vi.fn(),
    chatWithAssistant: vi.fn(),
  },
}));
const api = vi.mocked(learningPathsApi);

const renderAt = (url: string) => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(
    [
      { path: '/learning-path/user/:userPathId/task/:taskId', element: <TaskPage /> },
      { path: '/learning-path/user/:userPathId/task/:taskId/solve', element: <SolveRedirect /> },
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
  api.getLatestSubmission.mockResolvedValue(null);
  api.chatWithAssistant.mockResolvedValue({ role: 'assistant', content: 'Welcome to loops.' });
});

describe('TaskPage assistant', () => {
  it('shows the assistant beside the task and asks it to introduce the task', async () => {
    api.getTaskWorkspaceOverview.mockResolvedValue(makeWorkspaceOverview());
    renderAt('/learning-path/user/7/task/2');
    expect(await screen.findByText('Welcome to loops.')).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: 'AI Learning Assistant', hidden: true }),
    ).toBeInTheDocument();
    expect(screen.getByText('Your Solution')).toBeInTheDocument();
    expect(api.chatWithAssistant).toHaveBeenCalledTimes(1);
    expect(api.chatWithAssistant).toHaveBeenCalledWith(7, 2, {
      messages: [],
      language: 'go',
    });
  });

  it('does not ask the assistant when the task cannot be opened', async () => {
    api.getTaskWorkspaceOverview.mockRejectedValue(
      new ApiError('Complete your current task first', 403, false, { current_task_id: 9 }),
    );
    renderAt('/learning-path/user/7/task/2');
    await screen.findByText('This task is locked');
    expect(api.chatWithAssistant).not.toHaveBeenCalled();
  });

  it('switches between the task and the assistant with the tabs', async () => {
    api.getTaskWorkspaceOverview.mockResolvedValue(makeWorkspaceOverview());
    renderAt('/learning-path/user/7/task/2');
    await screen.findByText('Welcome to loops.');
    const tab = screen.getByRole('tab', { name: 'Assistant' });
    expect(tab).toHaveAttribute('aria-selected', 'false');
    tab.click();
    expect(
      await screen.findByRole('tab', { name: 'Assistant', selected: true }),
    ).toBeInTheDocument();
    // The conversation stays mounted when the learner switches tabs.
    expect(screen.getByText('Welcome to loops.')).toBeInTheDocument();
    expect(api.chatWithAssistant).toHaveBeenCalledTimes(1);
  });
});

describe('TaskPage', () => {
  it('renders the sections in order', async () => {
    api.getTaskWorkspaceOverview.mockResolvedValue(makeWorkspaceOverview());
    renderAt('/learning-path/user/7/task/2');
    await screen.findByText('About this task');
    const order = [
      screen.getByRole('heading', { name: 'Loops' }),
      screen.getByText('About this task'),
      screen.getByText('Your Challenge'),
      screen.getByText('Hints'),
      screen.getByText('Your Solution'),
      screen.getByRole('navigation', { name: 'Task navigation' }),
    ];
    order.slice(1).forEach((el, i) => {
      expect(order[i].compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    });
    expect(api.getTaskWorkspaceOverview).toHaveBeenCalledWith(7, 2);
  });

  it('shows not found for invalid ids without calling the API', () => {
    renderAt('/learning-path/user/7/task/abc');
    expect(screen.getByText(/couldn't find that task/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Back to Learning Paths/ })).toHaveAttribute(
      'href',
      '/learning-paths',
    );
    expect(api.getTaskWorkspaceOverview).not.toHaveBeenCalled();
  });

  it('shows not found on a 404', async () => {
    api.getTaskWorkspaceOverview.mockRejectedValue(new ApiError('Task not found', 404));
    renderAt('/learning-path/user/7/task/2');
    expect(await screen.findByText(/couldn't find that task/)).toBeInTheDocument();
  });

  it('shows only the locked notice on a 403 with the current task id', async () => {
    api.getTaskWorkspaceOverview.mockRejectedValue(
      new ApiError('Complete your current task first', 403, false, { current_task_id: 9 }),
    );
    renderAt('/learning-path/user/7/task/2');
    expect(await screen.findByText('This task is locked')).toBeInTheDocument();
    expect(screen.queryByText('Your Solution')).not.toBeInTheDocument();
    expect(screen.queryByText('Your Challenge')).not.toBeInTheDocument();
  });

  it('shows an error with retry for other failures', async () => {
    api.getTaskWorkspaceOverview.mockRejectedValue(new ApiError('Boom', 500));
    renderAt('/learning-path/user/7/task/2');
    expect(await screen.findByText('Boom')).toBeInTheDocument();
    api.getTaskWorkspaceOverview.mockResolvedValue(makeWorkspaceOverview());
    screen.getByRole('button', { name: /retry|try again/i }).click();
    expect(await screen.findByText('Your Solution')).toBeInTheDocument();
  });

  it('treats a 403 without a valid body as a generic error', async () => {
    api.getTaskWorkspaceOverview.mockRejectedValue(new ApiError('Forbidden', 403));
    renderAt('/learning-path/user/7/task/2');
    expect(await screen.findByText('Forbidden')).toBeInTheDocument();
    expect(screen.queryByText('This task is locked')).not.toBeInTheDocument();
  });

  it('shows the concept description and no workspace when the task has no definition', async () => {
    const base = makeWorkspaceOverview();
    api.getTaskWorkspaceOverview.mockResolvedValue({
      ...base,
      task: { ...base.task, definition: null },
    });
    renderAt('/learning-path/user/7/task/2');
    expect((await screen.findAllByText('Repeat work.')).length).toBeGreaterThan(0);
    expect(screen.queryByText('Your Solution')).not.toBeInTheDocument();
    expect(screen.queryByText('Hints')).not.toBeInTheDocument();
  });
  it('redirects /solve to the task route', async () => {
    api.getTaskWorkspaceOverview.mockResolvedValue(makeWorkspaceOverview());
    const router = renderAt('/learning-path/user/7/task/2/solve');
    expect(await screen.findByText('Your Solution')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/2');
    expect(router.state.historyAction).toBe('REPLACE');
  });
});
