import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { AuthProvider } from '@/features/auth';
import { theme } from '@/theme';
import { routes } from '../router';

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

const json = (status: number, success: boolean, message: string, data: unknown) =>
  new Response(JSON.stringify({ success, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

function stubFetch(signOutResponse: () => Response | Promise<Response>) {
  const fetchMock = vi.fn((input: RequestInfo | URL) => {
    const url = String(input);
    if (url.endsWith('/api/v1/auth/me')) {
      return Promise.resolve(json(200, true, 'OK', user));
    }
    if (url.endsWith('/api/v1/auth/signout')) {
      return Promise.resolve(signOutResponse());
    }
    return Promise.resolve(json(404, false, 'Not found', null));
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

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

async function logout() {
  const trigger = await screen.findByRole('button', { name: /Ada Lovelace/ });
  await userEvent.click(trigger);
  await userEvent.click(screen.getByRole('menuitem', { name: 'Logout' }));
}

const signOutCalls = (fetchMock: ReturnType<typeof stubFetch>) =>
  fetchMock.mock.calls.filter(([input]) => String(input).endsWith('/api/v1/auth/signout'));

describe('AuthenticatedLayout logout', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('sends the sign-out request and lands on /signin', async () => {
    const fetchMock = stubFetch(() => json(200, true, 'Signed out', null));
    const router = renderAt('/dashboard');

    await logout();

    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/signin');
    });
    expect(signOutCalls(fetchMock)).toHaveLength(1);
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
  });

  it('still lands on /signin when the sign-out request fails', async () => {
    const fetchMock = stubFetch(() => json(500, false, 'Server error', null));
    const router = renderAt('/dashboard');

    await logout();

    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/signin');
    });
    expect(signOutCalls(fetchMock)).toHaveLength(1);
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
  });

  it('still lands on /signin when the sign-out request has a network error', async () => {
    const fetchMock = stubFetch(() => {
      throw new TypeError('Failed to fetch');
    });
    const router = renderAt('/dashboard');

    await logout();

    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/signin');
    });
    expect(signOutCalls(fetchMock)).toHaveLength(1);
  });
});
