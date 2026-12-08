import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { sessionStore } from '../../session/sessionStore';
import { ApiError, authApi, resetRefreshState } from '../authApi';

const authData = {
  user: {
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
  },
  access_token: 'ACCESS',
  access_token_expires_at: '2026-02-01T00:00:00Z',
  refresh_token: 'NEW-REFRESH',
  refresh_token_expires_at: '2026-03-01T00:00:00Z',
  token_type: 'Bearer',
};

const respond = (status: number, success: boolean, message: string, data: unknown): Response =>
  new Response(JSON.stringify({ success, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('authApi.changePassword', () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    fetchMock = vi.fn();
    vi.stubGlobal('fetch', fetchMock);
    sessionStore.set('OLD-REFRESH');
    resetRefreshState();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    sessionStore.clear();
  });

  it('posts both passwords with credentials and keeps the new refresh token', async () => {
    fetchMock.mockResolvedValue(respond(200, true, 'Password updated', authData));
    await authApi.changePassword({
      current_password: 'old password',
      new_password: 'new password',
    });
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/auth/change-password');
    expect(init.method).toBe('POST');
    expect(init.credentials).toBe('include');
    expect(JSON.parse(init.body as string)).toEqual({
      current_password: 'old password',
      new_password: 'new password',
    });
    expect(sessionStore.get()).toBe('NEW-REFRESH');
  });

  it('does not touch the session when the server rejects the password, and does not refresh', async () => {
    fetchMock.mockResolvedValue(respond(422, false, 'Current password is incorrect', null));
    await expect(
      authApi.changePassword({ current_password: 'nope nope', new_password: 'new password' }),
    ).rejects.toMatchObject({ status: 422, message: 'Current password is incorrect' });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(sessionStore.get()).toBe('OLD-REFRESH');
  });

  it('rejects an unexpected success payload', async () => {
    fetchMock.mockResolvedValue(respond(200, true, 'ok', { nope: true }));
    await expect(
      authApi.changePassword({ current_password: 'a', new_password: 'b' }),
    ).rejects.toBeInstanceOf(ApiError);
    expect(sessionStore.get()).toBe('OLD-REFRESH');
  });
});
