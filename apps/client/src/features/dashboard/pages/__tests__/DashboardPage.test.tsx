import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { dashboardApi } from '../../api/dashboardApi';
import { dashboardRoutes } from '../../dashboard.routes';
import {
  activeDashboard,
  emptyDashboard,
} from '../../schemas/__tests__/testdata/dashboardFixtures';

vi.mock('@/features/auth', () => ({
  useAuth: () => ({ user: { first_name: 'Ada' } }),
  apiRequest: vi.fn(),
  ApiError: class ApiError extends Error {},
}));

vi.mock('../../api/dashboardApi', () => ({ dashboardApi: { getDashboard: vi.fn() } }));
const api = vi.mocked(dashboardApi);

const renderDashboard = () => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(
    [...dashboardRoutes, { path: '*', element: <p>elsewhere</p> }],
    { initialEntries: ['/dashboard'] },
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

describe('DashboardPage', () => {
  it('shows loading skeletons first', () => {
    api.getDashboard.mockReturnValue(new Promise(() => {}));
    renderDashboard();
    expect(screen.getByRole('status', { name: 'Loading your dashboard' })).toBeInTheDocument();
    expect(screen.getAllByTestId('dashboard-skeleton').length).toBeGreaterThan(0);
    expect(screen.getByRole('heading', { level: 1, name: 'Overview' })).toBeInTheDocument();
  });

  it("requests the dashboard for the browser's time zone", async () => {
    api.getDashboard.mockResolvedValue(emptyDashboard);
    renderDashboard();
    await screen.findByText('Your learning journey starts here.');
    expect(api.getDashboard).toHaveBeenCalledWith(Intl.DateTimeFormat().resolvedOptions().timeZone);
  });

  it('greets the user and shows the active dashboard', async () => {
    api.getDashboard.mockResolvedValue(activeDashboard);
    renderDashboard();
    expect(await screen.findByRole('heading', { name: 'Welcome back, Ada' })).toBeVisible();
    expect(screen.getByRole('region', { name: 'Active learning paths' })).toBeVisible();
  });

  it('shows an error with a retry that loads the data', async () => {
    api.getDashboard.mockRejectedValueOnce(new Error('Server is down'));
    api.getDashboard.mockResolvedValueOnce(activeDashboard);
    renderDashboard();
    expect(await screen.findByRole('alert')).toHaveTextContent('Server is down');
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: 'Welcome back, Ada' })).toBeVisible(),
    );
    expect(api.getDashboard).toHaveBeenCalledTimes(2);
  });

  it('leaves the dashboard from the empty state to the learning paths', async () => {
    api.getDashboard.mockResolvedValue(emptyDashboard);
    const router = renderDashboard();
    await userEvent.click(await screen.findByRole('link', { name: 'Explore Learning Paths' }));
    expect(router.state.location.pathname).toBe('/learning-paths');
  });
});
