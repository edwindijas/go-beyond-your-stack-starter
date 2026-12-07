import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import fc from 'fast-check';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { AuthProvider } from '@/features/auth';
import { theme } from '@/theme';
import { routes } from '../router';

const REGISTERED = [
  'dashboard',
  'skills',
  'learning-paths',
  'assessments',
  'progress',
  'settings',
  'signin',
  'signup',
];

const segment = fc
  .stringMatching(/^[a-z0-9][a-z0-9-]{0,11}$/)
  .filter((s) => !REGISTERED.includes(s));

const unknownPath = fc
  .tuple(segment, fc.array(segment, { maxLength: 3 }))
  .map(([first, rest]) => '/' + [first, ...rest].join('/'));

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

describe('router unknown paths', () => {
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

  // Feature: deepdive-sidebar-shell, Property 5: Unknown paths render not-found
  // **Validates: Requirements 8.6**
  it('renders the not-found page and no page scaffold for any unknown first segment', async () => {
    await fc.assert(
      fc.asyncProperty(unknownPath, async (path) => {
        const { unmount } = renderAt(path);
        try {
          expect(
            await screen.findByRole('heading', { name: 'Page not found' }),
          ).toBeInTheDocument();
          expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
          expect(screen.queryByRole('navigation', { name: 'Main' })).not.toBeInTheDocument();
          expect(screen.queryByText('Hello World!')).not.toBeInTheDocument();
        } finally {
          unmount();
        }
      }),
      { numRuns: 100 },
    );
  });
});
