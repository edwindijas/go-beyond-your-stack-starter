import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { sessionStore } from '../session/sessionStore';
import { ApiError, authApi, resetRefreshState } from './authApi';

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

const authData = (refreshToken: string) => ({
  user,
  access_token: 'access',
  access_token_expires_at: '2024-01-02T00:00:00Z',
  refresh_token: refreshToken,
  refresh_token_expires_at: '2024-02-01T00:00:00Z',
  token_type: 'Bearer',
});

const envelope = (status: number, data: unknown = null, message = 'msg'): Response =>
  new Response(JSON.stringify({ success: status < 400, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

const urlOf = (call: unknown[]): string => String(call[0]);

describe('authApi silent refresh', () => {
  const fetchMock = vi.fn<typeof fetch>();

  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
    sessionStore.clear();
    resetRefreshState();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    sessionStore.clear();
    resetRefreshState();
  });

  it('refreshes once on 401, retries, and replaces the stored token (8.1, 8.2)', async () => {
    sessionStore.set('old-token');
    fetchMock
      .mockResolvedValueOnce(envelope(401, null, 'expired'))
      .mockResolvedValueOnce(envelope(200, authData('new-token')))
      .mockResolvedValueOnce(envelope(200, user));

    await expect(authApi.getMe()).resolves.toMatchObject({ id: 'u1' });

    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(urlOf(fetchMock.mock.calls[0])).toContain('/api/v1/auth/me');
    expect(urlOf(fetchMock.mock.calls[1])).toContain('/api/v1/auth/refresh');
    expect(JSON.parse(String(fetchMock.mock.calls[1][1]?.body))).toEqual({
      refresh_token: 'old-token',
    });
    expect(urlOf(fetchMock.mock.calls[2])).toContain('/api/v1/auth/me');
    expect(sessionStore.get()).toBe('new-token');
  });

  it('throws the 401 without refreshing when no token is stored (8.6)', async () => {
    fetchMock.mockResolvedValueOnce(envelope(401, null, 'unauthorized'));

    await expect(authApi.getMe()).rejects.toMatchObject({ status: 401 });

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(urlOf(fetchMock.mock.calls[0])).not.toContain('/refresh');
  });

  it('does not refresh a second time when the retry is still 401 (8.5)', async () => {
    sessionStore.set('old-token');
    fetchMock
      .mockResolvedValueOnce(envelope(401))
      .mockResolvedValueOnce(envelope(200, authData('new-token')))
      .mockResolvedValueOnce(envelope(401));

    const err = await authApi.getMe().catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(401);
    expect(fetchMock).toHaveBeenCalledTimes(3);
    const refreshCalls = fetchMock.mock.calls.filter((c) => urlOf(c).includes('/refresh'));
    expect(refreshCalls).toHaveLength(1);
  });

  it.each([
    ['signIn', () => authApi.signIn({ email: 'a@b.co', password: 'password1' })],
    [
      'signUp',
      () =>
        authApi.signUp({
          first_name: 'Ada',
          last_name: 'Lovelace',
          email: 'a@b.co',
          password: 'password1',
        }),
    ],
  ])('does not refresh when %s returns 401 (8.7)', async (_name, call) => {
    sessionStore.set('old-token');
    fetchMock.mockResolvedValueOnce(envelope(401, null, 'bad credentials'));

    await expect(call()).rejects.toMatchObject({ status: 401 });

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(sessionStore.get()).toBe('old-token');
  });

  it('does not retry or re-refresh when refresh itself returns 401 (8.7)', async () => {
    sessionStore.set('old-token');
    fetchMock.mockResolvedValueOnce(envelope(401, null, 'refresh rejected'));

    const err = await authApi.refresh().catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(401);
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('propagates an ApiError when the refresh during a retry fails with 401', async () => {
    sessionStore.set('old-token');
    fetchMock
      .mockResolvedValueOnce(envelope(401))
      .mockResolvedValueOnce(envelope(401, null, 'refresh rejected'));

    const err = await authApi.getMe().catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(401);
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(urlOf(fetchMock.mock.calls[1])).toContain('/api/v1/auth/refresh');
  });
});
