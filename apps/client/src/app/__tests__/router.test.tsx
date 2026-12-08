import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { AuthProvider, authRoutes } from '@/features/auth';
import { Shell } from '@/layout/shell';
import { theme } from '@/theme';
import { routes } from '../router';
import routerSource from '../router.tsx?raw';

const protectedPaths = [
  '/dashboard',
  '/skills',
  '/learning-paths',
  '/skill-gap',
  '/assessments',
  '/progress',
  '/settings/profile',
  '/settings/skills',
  '/settings/account',
];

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

const jsonResponse = (status: number, success: boolean, message: string, data: unknown) =>
  new Response(JSON.stringify({ success, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

function stubFetch(authenticated: boolean) {
  vi.stubGlobal(
    'fetch',
    vi.fn((input: RequestInfo | URL) => {
      const url = String(input);
      if (authenticated && url.endsWith('/api/v1/auth/me')) {
        return Promise.resolve(jsonResponse(200, true, 'OK', user));
      }
      return Promise.resolve(jsonResponse(401, false, 'Unauthorized', null));
    }),
  );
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

describe('router', () => {
  beforeEach(() => {
    stubFetch(false);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('composes authRoutes from the auth feature barrel only', () => {
    const shell = routes.find((route) => route.Component === Shell);
    expect(shell?.children).toEqual(expect.arrayContaining(authRoutes));

    const authImports = routerSource
      .split('\n')
      .filter((line) => line.startsWith('import') && line.includes('features/auth'));
    expect(authImports).toEqual(["import { authRoutes, RequireAuth } from '@/features/auth';"]);
  });

  it('renders the Sign in page inside the shell at /signin when unauthenticated', async () => {
    renderAt('/signin');
    const heading = await screen.findByRole('heading', { name: 'Sign in' });
    expect(screen.getByRole('banner')).toBeInTheDocument();
    expect(screen.getByRole('main')).toContainElement(heading);
  });

  it('renders the Sign up page inside the shell at /signup when unauthenticated', async () => {
    renderAt('/signup');
    const heading = await screen.findByRole('heading', { name: 'Create your account' });
    expect(screen.getByRole('banner')).toBeInTheDocument();
    expect(screen.getByRole('main')).toContainElement(heading);
  });

  it('renders the not-found page for an unknown path', async () => {
    renderAt('/nope');
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeInTheDocument();
  });

  it.each(['/signin', '/signup'])('shows no sidebar at %s', async (path) => {
    renderAt(path);
    await screen.findByRole('main');
    expect(document.querySelector('aside')).toBeNull();
    expect(screen.queryByRole('navigation', { name: 'Main' })).not.toBeInTheDocument();
  });

  describe('unauthenticated', () => {
    it.each(protectedPaths)('redirects %s to /signin', async (path) => {
      const router = renderAt(path);
      await waitFor(() => expect(router.state.location.pathname).toBe('/signin'));
      expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
      expect(document.querySelector('aside')).toBeNull();
    });
  });

  describe('authenticated', () => {
    beforeEach(() => {
      stubFetch(true);
    });

    it('redirects / to /dashboard', async () => {
      const router = renderAt('/');
      await waitFor(() => expect(router.state.location.pathname).toBe('/dashboard'));
      expect(await screen.findByRole('navigation', { name: 'Main' })).toBeInTheDocument();
    });

    it.each(['/signin', '/signup'])('redirects %s to /dashboard', async (path) => {
      const router = renderAt(path);
      await waitFor(() => expect(router.state.location.pathname).toBe('/dashboard'));
      expect(await screen.findByRole('navigation', { name: 'Main' })).toBeInTheDocument();
    });

    it('redirects /settings/skills to /settings/profile', async () => {
      const router = renderAt('/settings/skills');
      await waitFor(() => expect(router.state.location.pathname).toBe('/settings/profile'));
      expect(await screen.findByRole('heading', { level: 1, name: 'Profile' })).toBeInTheDocument();
    });
    it.each(protectedPaths.filter((p) => p !== '/settings/skills'))(
      'renders %s inside main with the sidebar',
      async (path) => {
        const router = renderAt(path);
        const nav = await screen.findByRole('navigation', { name: 'Main' });
        expect(router.state.location.pathname).toBe(path);
        expect(nav.closest('aside')).not.toBeNull();
        const main = screen.getByRole('main');
        expect(main).not.toBeEmptyDOMElement();
        expect(main).not.toContainElement(nav);
      },
    );
  });
});
