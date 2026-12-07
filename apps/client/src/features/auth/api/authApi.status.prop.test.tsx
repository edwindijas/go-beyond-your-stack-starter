import fc from 'fast-check';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { sessionStore } from '../session/sessionStore';
import { ApiError, authApi, resetRefreshState } from './authApi';

// Feature: client-auth, Property 6: Non-2xx responses always surface as a matching ApiError
describe('authApi non-2xx responses (Property 6)', () => {
  beforeEach(() => {
    sessionStore.clear();
    resetRefreshState();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    sessionStore.clear();
    resetRefreshState();
  });

  it('rejects with an ApiError carrying the response status and envelope message', async () => {
    const statusArb = fc.integer({ min: 100, max: 599 }).filter((s) => s < 200 || s > 299);

    await fc.assert(
      fc.asyncProperty(statusArb, fc.string(), async (status, message) => {
        sessionStore.clear();
        resetRefreshState();
        // A fake response is used because Response rejects 1xx/3xx statuses.
        const fakeResponse = {
          ok: false,
          status,
          json: () => Promise.resolve({ success: false, message, data: null }),
        };
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(fakeResponse));

        const err = await authApi
          .signIn({ email: 'a@b.co', password: 'secret123' })
          .then(() => null)
          .catch((e: unknown) => e);

        expect(err).toBeInstanceOf(ApiError);
        expect((err as ApiError).status).toBe(status);
        expect((err as ApiError).message).toBe(message);
      }),
      { numRuns: 100 },
    );
  });
});
