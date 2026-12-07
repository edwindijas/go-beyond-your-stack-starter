import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiError, resetRefreshState } from '../api/authApi';
import { sessionStore } from '../session/sessionStore';
import { AuthProvider, authKeys, useAuth } from './useAuth';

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
  access_token: 'ACCESS',
  access_token_expires_at: '2026-02-01T00:00:00Z',
  refresh_token: 'REFRESH-1',
  refresh_token_expires_at: '2026-03-01T00:00:00Z',
  token_type: 'Bearer',
};

const envelope = (data: unknown, status = 200, message = 'ok'): Response =>
  new Response(JSON.stringify({ success: status < 300, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

const signInBody = { email: 'ada@example.com', password: 'password1' };
const signUpBody = { first_name: 'Ada', last_name: 'Lovelace', ...signInBody };

type Handler = (url: string) => Response | Promise<Response>;

describe('useAuth', () => {
  let queryClient: QueryClient;
  let handler: Handler;

  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>{children}</AuthProvider>
    </QueryClientProvider>
  );

  const setup = () => renderHook(() => useAuth(), { wrapper });

  beforeEach(() => {
    queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    handler = () => envelope(null, 500, 'unhandled');
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string) => Promise.resolve(handler(url))),
    );
    sessionStore.clear();
    resetRefreshState();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    queryClient.clear();
    sessionStore.clear();
  });

  it('is loading first, then authenticated when getMe succeeds (6.3, 6.4, 6.5)', async () => {
    handler = () => envelope(user);
    const { result } = setup();

    expect(result.current.state).toBe('loading');
    expect(result.current.user).toBeNull();

    await waitFor(() => expect(result.current.state).toBe('authenticated'));
    expect(result.current.user).toEqual(user);
    expect(result.current.error).toBeNull();
  });

  it('is unauthenticated when getMe returns 401 and no refresh is possible (6.6)', async () => {
    handler = () => envelope(null, 401, 'Unauthorized');
    const { result } = setup();

    await waitFor(() => expect(result.current.state).toBe('unauthenticated'));
    expect(result.current.user).toBeNull();
  });

  it.each([
    ['network failure', () => Promise.reject(new TypeError('offline')) as never, 0],
    ['5xx response', () => envelope(null, 503, 'Unavailable'), 503],
  ])(
    'keeps the previous state and exposes the error on %s (6.7)',
    async (_name, failure, status) => {
      handler = () => envelope(user);
      const { result } = setup();
      await waitFor(() => expect(result.current.state).toBe('authenticated'));

      handler = failure;
      await act(async () => {
        await queryClient.refetchQueries({ queryKey: authKeys.me });
      });

      await waitFor(() => expect(result.current.error).toBeInstanceOf(ApiError));
      expect((result.current.error as ApiError).status).toBe(status);
      expect(result.current.state).toBe('authenticated');
      expect(result.current.user).toEqual(user);
    },
  );

  it.each([
    ['signIn', signInBody],
    ['signUp', signUpBody],
  ] as const)(
    '%s success stores the refresh token and sets the user (6.8)',
    async (action, body) => {
      handler = (url) =>
        url.endsWith('/me') ? envelope(null, 401, 'no') : envelope(authData, 200);
      const { result } = setup();
      await waitFor(() => expect(result.current.state).toBe('unauthenticated'));

      await act(async () => {
        await result.current[action](body as never);
      });

      expect(sessionStore.get()).toBe('REFRESH-1');
      expect(queryClient.getQueryData(authKeys.me)).toEqual(user);
      await waitFor(() => expect(result.current.state).toBe('authenticated'));
      expect(result.current.user).toEqual(user);
    },
  );

  it.each([
    ['signIn', 'signInPending', signInBody],
    ['signUp', 'signUpPending', signUpBody],
  ] as const)('%s pending flag is true only while in flight (6.2)', async (action, flag, body) => {
    let release: (r: Response) => void = () => undefined;
    handler = (url) =>
      url.endsWith('/me')
        ? envelope(null, 401, 'no')
        : new Promise<Response>((resolve) => {
            release = resolve;
          });
    const { result } = setup();
    await waitFor(() => expect(result.current.state).toBe('unauthenticated'));
    expect(result.current[flag]).toBe(false);

    let pending: Promise<unknown> = Promise.resolve();
    act(() => {
      pending = result.current[action](body as never);
    });
    await waitFor(() => expect(result.current[flag]).toBe(true));

    await act(async () => {
      release(envelope(authData));
      await pending;
    });
    await waitFor(() => expect(result.current[flag]).toBe(false));
  });

  it('exposes signOutPending while sign-out is in flight (6.2)', async () => {
    let release: (r: Response) => void = () => undefined;
    handler = (url) =>
      url.endsWith('/me')
        ? envelope(user)
        : new Promise<Response>((resolve) => {
            release = resolve;
          });
    const { result } = setup();
    await waitFor(() => expect(result.current.state).toBe('authenticated'));

    let pending: Promise<unknown> = Promise.resolve();
    act(() => {
      pending = result.current.signOut();
    });
    await waitFor(() => expect(result.current.signOutPending).toBe(true));

    await act(async () => {
      release(envelope(null));
      await pending;
    });
    await waitFor(() => expect(result.current.signOutPending).toBe(false));
  });

  it.each([
    ['signIn', 'signInError', signInBody],
    ['signUp', 'signUpError', signUpBody],
  ] as const)(
    '%s failure is exposed only on its own error field (6.2)',
    async (action, field, body) => {
      handler = (url) =>
        url.endsWith('/me') ? envelope(null, 401, 'no') : envelope(null, 409, 'Conflict');
      const { result } = setup();
      await waitFor(() => expect(result.current.state).toBe('unauthenticated'));

      await act(async () => {
        await result.current[action](body as never).catch(() => undefined);
      });

      await waitFor(() => expect(result.current[field]).toBeInstanceOf(ApiError));
      expect((result.current[field] as ApiError).status).toBe(409);
      const others = (['signInError', 'signUpError', 'signOutError'] as const).filter(
        (f) => f !== field,
      );
      others.forEach((f) => expect(result.current[f]).toBeNull());
      expect(sessionStore.get()).toBeNull();
      expect(result.current.state).toBe('unauthenticated');
    },
  );

  it.each([
    ['server success', () => envelope(null, 200)],
    ['server failure', () => envelope(null, 500, 'boom')],
    ['network failure', () => Promise.reject(new TypeError('offline')) as never],
  ])('signOut clears the session store and cache on %s (6.9)', async (_name, signOutResponse) => {
    handler = (url) => (url.endsWith('/me') ? envelope(user) : signOutResponse());
    const { result } = setup();
    await waitFor(() => expect(result.current.state).toBe('authenticated'));
    sessionStore.set('REFRESH-1');
    queryClient.setQueryData(['skills'], [{ id: 1 }]);

    await act(async () => {
      await result.current.signOut().catch(() => undefined);
    });

    expect(sessionStore.get()).toBeNull();
    expect(queryClient.getQueryData(['skills'])).toBeUndefined();
    await waitFor(() => expect(result.current.state).toBe('unauthenticated'));
    expect(result.current.user).toBeNull();
  });

  it('exposes the sign-out error when the server call fails (6.2, 6.9)', async () => {
    handler = (url) => (url.endsWith('/me') ? envelope(user) : envelope(null, 500, 'boom'));
    const { result } = setup();
    await waitFor(() => expect(result.current.state).toBe('authenticated'));

    await act(async () => {
      await result.current.signOut().catch(() => undefined);
    });

    await waitFor(() => expect(result.current.signOutError).toBeInstanceOf(ApiError));
  });

  it('throws a descriptive error outside an AuthProvider (6.10)', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => undefined);
    expect(() => renderHook(() => useAuth())).toThrow(
      'useAuth must be used within an AuthProvider',
    );
    spy.mockRestore();
  });
});
