import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { vi } from 'vitest';
import { theme } from '@/theme';
import type { AuthState } from '../../hooks/useAuth';
import { useAuth } from '../../hooks/useAuth';
import { RequireAuth, RequireGuest } from '../RouteGuard';

vi.mock('../../hooks/useAuth');

const mockState = (state: AuthState) => {
  vi.mocked(useAuth).mockReturnValue({ state } as ReturnType<typeof useAuth>);
};

const renderAt = (path: string) => {
  const router = createMemoryRouter(
    [
      {
        element: <RequireAuth />,
        children: [{ path: '/', element: <p>Home page</p> }],
      },
      {
        element: <RequireGuest />,
        children: [{ path: '/signin', element: <p>Sign in page</p> }],
      },
      { path: '/dashboard', element: <p>Dashboard page</p> },
      { path: '*', element: <p>Not found page</p> },
    ],
    { initialEntries: [path] },
  );
  render(
    <ThemeProvider theme={theme}>
      <RouterProvider router={router} />
    </ThemeProvider>,
  );
  return router;
};

describe('RouteGuard', () => {
  afterEach(() => {
    vi.resetAllMocks();
  });

  describe('RequireAuth', () => {
    it('shows a loading indicator and does not redirect while loading', () => {
      mockState('loading');
      const router = renderAt('/');
      expect(screen.getByRole('status')).toBeInTheDocument();
      expect(screen.queryByText('Home page')).not.toBeInTheDocument();
      expect(router.state.location.pathname).toBe('/');
    });

    it('renders the protected route when authenticated', () => {
      mockState('authenticated');
      renderAt('/');
      expect(screen.getByText('Home page')).toBeInTheDocument();
    });

    it('redirects to /signin when unauthenticated', () => {
      mockState('unauthenticated');
      const router = renderAt('/');
      expect(router.state.location.pathname).toBe('/signin');
      expect(screen.getByText('Sign in page')).toBeInTheDocument();
    });
  });

  describe('RequireGuest', () => {
    it('shows a loading indicator and does not redirect while loading', () => {
      mockState('loading');
      const router = renderAt('/signin');
      expect(screen.getByRole('status')).toBeInTheDocument();
      expect(screen.queryByText('Sign in page')).not.toBeInTheDocument();
      expect(router.state.location.pathname).toBe('/signin');
    });

    it('redirects to /dashboard when authenticated', () => {
      mockState('authenticated');
      const router = renderAt('/signin');
      expect(router.state.location.pathname).toBe('/dashboard');
      expect(screen.getByText('Dashboard page')).toBeInTheDocument();
    });

    it('renders the guest route when unauthenticated', () => {
      mockState('unauthenticated');
      renderAt('/signin');
      expect(screen.getByText('Sign in page')).toBeInTheDocument();
    });
  });

  describe('catch-all route', () => {
    it.each<AuthState>(['loading', 'authenticated', 'unauthenticated'])(
      'stays reachable when %s',
      (state) => {
        mockState(state);
        const router = renderAt('/does-not-exist');
        expect(router.state.location.pathname).toBe('/does-not-exist');
        expect(screen.getByText('Not found page')).toBeInTheDocument();
      },
    );
  });
});
