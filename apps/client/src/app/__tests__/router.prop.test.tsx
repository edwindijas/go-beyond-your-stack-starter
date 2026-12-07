import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import fc from 'fast-check';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { AuthProvider } from '@/features/auth';
import { theme } from '@/theme';
import { routes } from '../router';

const scaffoldRoutes = [
  { path: '/dashboard', title: 'Overview' },
  { path: '/skills', title: 'My Skills' },
  { path: '/learning-paths', title: 'Learning Paths' },
  { path: '/assessments', title: 'Assessments' },
  { path: '/progress', title: 'Progress' },
  { path: '/settings/profile', title: 'Edit Profile' },
  { path: '/settings/skills', title: 'Edit Skills' },
  { path: '/settings/account', title: 'Account Settings' },
] as const;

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

function renderAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] });
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const result = render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <RouterProvider router={router} />
        </AuthProvider>
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return { router, ...result };
}

describe('router sidebar persistence', () => {
  beforeEach(() => {
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL) =>
        Promise.resolve(
          String(input).endsWith('/api/v1/auth/me')
            ? jsonResponse(200, true, 'OK', user)
            : jsonResponse(401, false, 'Unauthorized', null),
        ),
      ),
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  // Feature: deepdive-sidebar-shell, Property 2: Sidebar stays mounted across navigation
  // **Validates: Requirements 1.5, 3.6**
  it('keeps the same aside node and shows the target title for any pair of routes', async () => {
    await fc.assert(
      fc.asyncProperty(
        fc.constantFrom(...scaffoldRoutes),
        fc.constantFrom(...scaffoldRoutes),
        async (a, b) => {
          const { router, unmount } = renderAt(a.path);
          try {
            const main = await screen.findByRole('main');
            await within(main).findByRole('heading', { level: 1, name: a.title });
            const aside = document.querySelector('aside');
            expect(aside).not.toBeNull();

            await act(async () => {
              await router.navigate(b.path);
            });

            await waitFor(() =>
              expect(
                within(screen.getByRole('main')).getByRole('heading', {
                  level: 1,
                  name: b.title,
                }),
              ).toBeInTheDocument(),
            );
            expect(document.querySelector('aside')).toBe(aside);
            expect(aside?.isConnected).toBe(true);
          } finally {
            unmount();
          }
        },
      ),
      { numRuns: 100 },
    );
  });
});
