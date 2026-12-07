import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { Route, Routes } from 'react-router';
import type { SafeUser } from '../api/authApi';
import { AuthProvider, authKeys } from '../hooks/useAuth';
import { RequireAuth } from './RouteGuard';

const user: SafeUser = {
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

type Seed = 'loading' | 'authenticated' | 'unauthenticated';

const makeClient = (seed: Seed): QueryClient => {
  const client = new QueryClient({
    defaultOptions: { queries: { staleTime: Infinity, retry: false } },
  });
  if (seed === 'loading') {
    // A never-settling in-flight fetch keeps the Current_User query pending.
    void client.prefetchQuery({
      queryKey: authKeys.me,
      queryFn: () => new Promise<SafeUser>(() => undefined),
    });
  } else {
    client.setQueryData(authKeys.me, seed === 'authenticated' ? user : null);
  }
  return client;
};

const GuardedRoutes = ({ seed }: { seed: Seed }) => (
  <QueryClientProvider client={makeClient(seed)}>
    <AuthProvider>
      <Routes>
        <Route element={<RequireAuth />}>
          <Route path="/" element={<p>Protected content</p>} />
        </Route>
        <Route path="/signin" element={<p>Sign in page</p>} />
      </Routes>
    </AuthProvider>
  </QueryClientProvider>
);

const meta = {
  title: 'Features/Auth/RouteGuard',
  component: GuardedRoutes,
} satisfies Meta<typeof GuardedRoutes>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Loading: Story = { args: { seed: 'loading' } };

export const Authenticated: Story = { args: { seed: 'authenticated' } };

export const Unauthenticated: Story = { args: { seed: 'unauthenticated' } };
