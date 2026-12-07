import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { AuthProvider, authRoutes } from '@/features/auth';
import { theme } from '@/theme';
import { routes } from './router';
import routerSource from './router.tsx?raw';

function renderAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <RouterProvider router={router} />
        </AuthProvider>
      </QueryClientProvider>
    </ThemeProvider>,
  );
}

describe('router', () => {
  beforeEach(() => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve(
          new Response(JSON.stringify({ success: false, message: 'Unauthorized', data: null }), {
            status: 401,
            headers: { 'Content-Type': 'application/json' },
          }),
        ),
      ),
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('composes authRoutes from the auth feature barrel only', () => {
    const shell = routes[0];
    expect(shell?.children).toEqual(expect.arrayContaining(authRoutes));

    const authImports = routerSource
      .split('\n')
      .filter((line) => line.startsWith('import') && line.includes('features/auth'));
    expect(authImports).toEqual(["import { authRoutes } from '@/features/auth';"]);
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
});
