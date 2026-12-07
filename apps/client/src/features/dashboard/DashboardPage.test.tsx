import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AuthProvider } from '@/features/auth';
import { theme } from '@/theme';
import { DashboardPage } from './pages/DashboardPage';

const user = {
  id: 'u1',
  first_name: 'Ada',
  last_name: 'Lovelace',
  username: null,
  email: 'ada@example.com',
  is_active: true,
  email_verified_at: null,
  last_login_at: null,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

const envelope = (data: unknown, status = 200): Response =>
  new Response(JSON.stringify({ success: status < 400, message: 'msg', data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

type SignOutHandler = () => Promise<Response>;

// Stubs fetch: /me always succeeds, /signout is delegated to the given handler.
const stubFetch = (signOut: SignOutHandler) => {
  const fetchMock = vi.fn((input: string) =>
    input.endsWith('/auth/signout') ? signOut() : Promise.resolve(envelope(user)),
  );
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
};

const renderDashboard = () => {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const router = createMemoryRouter(
    [
      { path: '/', element: <DashboardPage /> },
      { path: '/signin', element: <p>Sign in page</p> },
    ],
    { initialEntries: ['/'] },
  );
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
};

describe('DashboardPage', () => {
  beforeEach(() => {
    stubFetch(() => Promise.resolve(envelope(null)));
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('shows Hello world and a logout button', () => {
    renderDashboard();
    expect(screen.getByRole('heading', { name: 'Hello world' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Log out' })).toBeInTheDocument();
  });

  it('disables the logout button while sign-out is pending', async () => {
    let release: (res: Response) => void = () => undefined;
    stubFetch(
      () =>
        new Promise<Response>((resolve) => {
          release = resolve;
        }),
    );
    renderDashboard();

    const button = screen.getByRole('button', { name: 'Log out' });
    expect(button).toBeEnabled();
    await userEvent.click(button);

    await waitFor(() => expect(screen.getByRole('button', { name: 'Log out' })).toBeDisabled());

    release(envelope(null));
    await waitFor(() => expect(screen.getByText('Sign in page')).toBeInTheDocument());
  });

  it('redirects to /signin with replace after sign-out succeeds', async () => {
    stubFetch(() => Promise.resolve(envelope(null)));
    const router = renderDashboard();

    await userEvent.click(screen.getByRole('button', { name: 'Log out' }));

    await waitFor(() => expect(router.state.location.pathname).toBe('/signin'));
    expect(router.state.historyAction).toBe('REPLACE');
  });

  it('redirects to /signin with replace after sign-out fails', async () => {
    stubFetch(() => Promise.resolve(envelope(null, 500)));
    const router = renderDashboard();

    await userEvent.click(screen.getByRole('button', { name: 'Log out' }));

    await waitFor(() => expect(router.state.location.pathname).toBe('/signin'));
    expect(router.state.historyAction).toBe('REPLACE');
  });
});
