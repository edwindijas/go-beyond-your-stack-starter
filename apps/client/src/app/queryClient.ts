import { QueryClient } from '@tanstack/react-query';

/**
 * Module-scope client shared by the whole app. Queries never retry: the only
 * failure handled by the auth `me` query is a 401, which is a 4xx and must not
 * be retried.
 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
    },
  },
});
