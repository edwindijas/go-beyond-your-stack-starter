import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiError, apiRequest, authKeys, jsonRequest } from '@/features/auth';
import { resetRefreshState } from '../authApi';
import { sessionStore } from '../../session/sessionStore';

const envelope = (status: number, data: unknown = null, message = 'msg'): Response =>
  new Response(JSON.stringify({ success: status < 400, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('shared request exports', () => {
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

  it('apiRequest sends cookies and returns the envelope data', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { ok: 1 }));

    await expect(apiRequest('/api/v1/users/me/profile')).resolves.toEqual({ ok: 1 });

    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toBe('/api/v1/users/me/profile');
    expect(init?.credentials).toBe('include');
    expect(init?.method).toBe('GET');
  });

  it('jsonRequest sends a JSON body with credentials', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { id: 'x' }));

    await expect(jsonRequest('PUT', '/api/v1/x', { a: 1 })).resolves.toEqual({ id: 'x' });

    const [, init] = fetchMock.mock.calls[0] ?? [];
    expect(init?.method).toBe('PUT');
    expect(init?.body).toBe('{"a":1}');
    expect(init?.credentials).toBe('include');
    expect(new Headers(init?.headers).get('Content-Type')).toBe('application/json');
  });

  it('jsonRequest omits the body when none is given', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200));

    await jsonRequest('DELETE', '/api/v1/x');

    const [, init] = fetchMock.mock.calls[0] ?? [];
    expect(init?.body).toBeUndefined();
  });

  it('throws ApiError with the envelope message on failure', async () => {
    fetchMock.mockResolvedValueOnce(envelope(409, null, 'locked'));

    const err = await apiRequest('/api/v1/x').catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 409, message: 'locked' });
  });

  it('refreshes once on a 401 and retries', async () => {
    sessionStore.set('R1');
    const authData = {
      user: {
        id: 'u1',
        first_name: 'A',
        last_name: 'B',
        username: null,
        email: 'a@b.co',
        is_active: true,
        email_verified_at: null,
        last_login_at: null,
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z',
      },
      access_token: 'a',
      access_token_expires_at: '2024-01-02T00:00:00Z',
      refresh_token: 'R2',
      refresh_token_expires_at: '2024-02-01T00:00:00Z',
      token_type: 'Bearer',
    };
    fetchMock
      .mockResolvedValueOnce(envelope(401, null, 'expired'))
      .mockResolvedValueOnce(envelope(200, authData))
      .mockResolvedValueOnce(envelope(200, { done: true }));

    await expect(apiRequest('/api/v1/x')).resolves.toEqual({ done: true });

    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(String(fetchMock.mock.calls[1]?.[0])).toBe('/api/v1/auth/refresh');
    expect(sessionStore.get()).toBe('R2');
  });

  it('exports the auth query keys', () => {
    expect(authKeys.me).toEqual(['auth', 'me']);
  });
});
