import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthProvider } from '@/features/auth';
import { learningPathsApi } from '@/features/learning-paths/api/learningPathsApi';
import {
  makeProgress,
  makeTask,
} from '@/features/learning-paths/components/__tests__/testdata/tasks';
import type { TaskOverview } from '@/features/learning-paths/schemas/overviewSchemas';
import { theme } from '@/theme';
import { routes } from '../router';

vi.mock('@/features/learning-paths/api/learningPathsApi', () => ({
  learningPathsApi: { getTaskOverview: vi.fn(), getQuestion: vi.fn(), submitAnswer: vi.fn() },
}));
const api = vi.mocked(learningPathsApi);

const user = {
  id: 'u1',
  first_name: 'Ada',
  last_name: 'Lovelace',
  username: null,
  email: 'ada@example.com',
  is_active: true,
  email_verified_at: null,
  last_login_at: null,
  created_at: '2024-01-01T00:00:00Z',
  updated_at: '2024-01-01T00:00:00Z',
};

const overview: TaskOverview = {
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
};

function renderAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <RouterProvider router={router} />
        </AuthProvider>
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return router;
}

describe('router: task lesson and solve routes', () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL) =>
        Promise.resolve(
          String(input).endsWith('/api/v1/auth/me')
            ? new Response(JSON.stringify({ success: true, message: 'OK', data: user }), {
                status: 200,
                headers: { 'Content-Type': 'application/json' },
              })
            : new Response(JSON.stringify({ success: false, message: 'Nope', data: null }), {
                status: 401,
                headers: { 'Content-Type': 'application/json' },
              }),
        ),
      ),
    );
    api.getTaskOverview.mockResolvedValue(overview);
    api.getQuestion.mockResolvedValue({
      question: 'Which loops?',
      options: [{ id: 'a', code: 'for {}' }],
    });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('renders the solve page inside the shell at the solve route', async () => {
    const router = renderAt('/learning-path/user/7/task/2/solve');
    expect(await screen.findByText('Write a loop.')).toBeInTheDocument();
    expect(await screen.findByRole('button', { name: 'Submit Answer' })).toBeInTheDocument();
    expect(screen.getByRole('main')).toContainElement(screen.getByText('Write a loop.'));
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/2/solve');
    expect(api.getTaskOverview).toHaveBeenCalledWith(7, 2);
  });

  it('renders the lesson page at the task route with a Submit Task action', async () => {
    renderAt('/learning-path/user/7/task/2');
    expect(await screen.findByRole('button', { name: 'Submit Task' })).toBeInTheDocument();
    expect(screen.queryByRole('region', { name: 'Current task' })).not.toBeInTheDocument();
  });

  it.each([
    '/learning-path/user/7/task/abc',
    '/learning-path/user/x/task/2',
    '/learning-path/user/7/task/abc/solve',
    '/learning-path/user/0/task/-1/solve',
  ])('shows not found for invalid ids at %s without calling the API', async (path) => {
    renderAt(path);
    expect(await screen.findByText(/couldn't find that task/)).toBeInTheDocument();
    expect(api.getTaskOverview).not.toHaveBeenCalled();
  });
});
