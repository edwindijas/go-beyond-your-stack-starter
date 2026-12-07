import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { Route, Routes } from 'react-router';
import { AuthProvider, authKeys } from '../hooks/useAuth';
import { LogoutButton } from './LogoutButton';

const makeClient = (): QueryClient => {
  const client = new QueryClient({
    defaultOptions: { queries: { staleTime: Infinity, retry: false } },
  });
  client.setQueryData(authKeys.me, null);
  return client;
};

const Example = () => (
  <QueryClientProvider client={makeClient()}>
    <AuthProvider>
      <Routes>
        <Route path="/" element={<LogoutButton />} />
        <Route path="/signin" element={<p>Sign in page</p>} />
      </Routes>
    </AuthProvider>
  </QueryClientProvider>
);

const meta = {
  title: 'Features/Auth/LogoutButton',
  component: Example,
} satisfies Meta<typeof Example>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
