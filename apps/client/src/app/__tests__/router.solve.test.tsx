import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthProvider } from '@/features/auth';
import { learningPathsApi } from '@/features/learning-paths/api/learningPathsApi';
import { makeWorkspaceOverview } from '@/features/learning-paths/pages/__tests__/testdata/taskOverview';
import { theme } from '@/theme';
import { routes } from '../router';

vi.mock('@/features/learning-paths/api/learningPathsApi', () => ({
  learningPathsApi: {
    getTaskWorkspaceOverview: vi.fn(),
    getLatestSubmission: vi.fn(),
    getQuestion: vi.fn(),
    submitAnswer: vi.fn(),
    submitCode: vi.fn(),
  },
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

describe('router: task page and solve redirect', () => {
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
    api.getTaskWorkspaceOverview.mockResolvedValue(makeWorkspaceOverview());
    api.getLatestSubmission.mockResolvedValue(null);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('renders the task page inside the shell at the task route', async () => {
    const router = renderAt('/learning-path/user/7/task/2');
    expect(await screen.findByText('Your Solution')).toBeInTheDocument();
    expect(screen.getByRole('main')).toContainElement(screen.getByText('Your Solution'));
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/2');
    expect(api.getTaskWorkspaceOverview).toHaveBeenCalledWith(7, 2);
  });

  it('redirects the solve route to the task route', async () => {
    const router = renderAt('/learning-path/user/7/task/2/solve');
    expect(await screen.findByText('Your Solution')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/learning-path/user/7/task/2');
  });

  it.each([
    '/learning-path/user/7/task/abc',
    '/learning-path/user/x/task/2',
    '/learning-path/user/7/task/abc/solve',
    '/learning-path/user/0/task/-1/solve',
  ])('shows not found for invalid ids at %s without calling the API', async (path) => {
    renderAt(path);
    expect(await screen.findByText(/couldn't find that task/)).toBeInTheDocument();
    expect(api.getTaskWorkspaceOverview).not.toHaveBeenCalled();
  });
});
