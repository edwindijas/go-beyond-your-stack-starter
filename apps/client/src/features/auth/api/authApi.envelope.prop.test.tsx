import fc from 'fast-check';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { envelopeSchema } from '../schemas/authSchemas';
import { sessionStore } from '../session/sessionStore';
import { ApiError, authApi, resetRefreshState } from './authApi';

// Feature: client-auth, Property 7: Malformed envelopes always throw a generic ApiError, never a parsed value
// **Validates: Requirements 4.9**

const calls: Array<[string, () => Promise<unknown>]> = [
  ['signIn', () => authApi.signIn({ email: 'a@b.co', password: 'password1' })],
  [
    'signUp',
    () => authApi.signUp({ email: 'a@b.co', password: 'password1', name: 'Ann' } as never),
  ],
  ['refresh', () => authApi.refresh()],
  ['signOut', () => authApi.signOut('tok')],
  ['getMe', () => authApi.getMe()],
];

const statuses = [200, 201, 400, 401, 403, 404, 422, 500, 503];

const invalidJson = fc
  .oneof(
    fc.jsonValue(),
    fc.constantFrom<unknown>(null, [], {}, 0, 'text', true),
    fc.record({ success: fc.jsonValue(), message: fc.jsonValue() }),
    fc.record({ message: fc.string() }),
    fc.record({ success: fc.boolean() }),
    fc.record({ success: fc.boolean(), message: fc.oneof(fc.integer(), fc.constant(null)) }),
    fc.record({
      success: fc.oneof(fc.string(), fc.integer(), fc.constant(null)),
      message: fc.string(),
    }),
  )
  .filter((v) => !envelopeSchema.safeParse(v).success)
  .map((v) => JSON.stringify(v));

const nonJson = fc.string().filter((s) => {
  try {
    JSON.parse(s);
    return false;
  } catch {
    return true;
  }
});

describe('authApi malformed envelopes (Property 7)', () => {
  beforeEach(() => {
    sessionStore.clear();
    resetRefreshState();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    sessionStore.clear();
    resetRefreshState();
  });

  it('rejects with ApiError and never resolves for any non-envelope body', async () => {
    await fc.assert(
      fc.asyncProperty(
        fc.oneof(invalidJson, nonJson),
        fc.constantFrom(...statuses),
        fc.integer({ min: 0, max: calls.length - 1 }),
        async (bodyText, status, idx) => {
          sessionStore.clear();
          resetRefreshState();
          const fetchMock = vi.fn(() => Promise.resolve(new Response(bodyText, { status })));
          vi.stubGlobal('fetch', fetchMock);
          const [name, call] = calls[idx];
          if (name === 'refresh') sessionStore.set('tok');

          let resolved = false;
          let error: unknown;
          try {
            await call();
            resolved = true;
          } catch (err) {
            error = err;
          }
          expect(resolved).toBe(false);
          expect(error).toBeInstanceOf(ApiError);
        },
      ),
      { numRuns: 100 },
    );
  });

  it('rejects for a 200 response with an array body', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => Promise.resolve(new Response('[]', { status: 200 }))),
    );
    await expect(authApi.getMe()).rejects.toBeInstanceOf(ApiError);
  });
});
