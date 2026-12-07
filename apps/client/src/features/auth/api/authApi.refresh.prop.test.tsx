import fc from 'fast-check';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { sessionStore } from '../session/sessionStore';
import { authApi, resetRefreshState } from './authApi';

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

const authData = {
  user,
  access_token: 'access-new',
  access_token_expires_at: '2026-01-01T00:15:00Z',
  refresh_token: 'refresh-new',
  refresh_token_expires_at: '2026-01-08T00:00:00Z',
  token_type: 'Bearer',
};

const envelope = (status: number, success: boolean, message: string, data: unknown): Response =>
  new Response(JSON.stringify({ success, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('authApi concurrent refresh (property)', () => {
  beforeEach(() => {
    resetRefreshState();
    sessionStore.clear();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    resetRefreshState();
    sessionStore.clear();
  });

  // Feature: client-auth, Property 13: Concurrent 401s trigger exactly one refresh
  // **Validates: Requirements 8.3**
  it('makes exactly one refresh call for N simultaneous 401s and resolves all N', async () => {
    await fc.assert(
      fc.asyncProperty(fc.integer({ min: 2, max: 20 }), async (n) => {
        resetRefreshState();
        sessionStore.clear();
        sessionStore.set('refresh-old');

        let meCalls = 0;
        let refreshCalls = 0;
        const fetchStub = vi.fn(async (input: RequestInfo | URL): Promise<Response> => {
          const url = String(input);
          if (url.endsWith('/api/v1/auth/refresh')) {
            refreshCalls += 1;
            // Keep the refresh in flight so every 401 can join it.
            await new Promise((resolve) => setTimeout(resolve, 5));
            return envelope(200, true, 'ok', authData);
          }
          meCalls += 1;
          return meCalls <= n
            ? envelope(401, false, 'unauthorized', null)
            : envelope(200, true, 'ok', user);
        });
        vi.stubGlobal('fetch', fetchStub);

        const results = await Promise.all(Array.from({ length: n }, () => authApi.getMe()));

        expect(refreshCalls).toBe(1);
        expect(meCalls).toBe(2 * n);
        expect(results).toHaveLength(n);
        for (const result of results) {
          expect(result).toEqual(user);
        }
        expect(sessionStore.get()).toBe('refresh-new');
      }),
      { numRuns: 100 },
    );
  });
});
