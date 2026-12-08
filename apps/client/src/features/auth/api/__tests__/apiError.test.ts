import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiError, apiRequest } from '@/features/auth';
import { resetRefreshState } from '../authApi';
import { sessionStore } from '../../session/sessionStore';

const envelope = (status: number, data: unknown, message = 'locked'): Response =>
  new Response(JSON.stringify({ success: false, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('ApiError data', () => {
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

  it('keeps existing constructor calls valid with no data', () => {
    const err = new ApiError('boom', 500);
    expect(err.data).toBeUndefined();
    expect(err.isNetworkError).toBe(false);
    expect(new ApiError('net', 0, true).isNetworkError).toBe(true);
  });

  it('exposes the error envelope data on a 403', async () => {
    const data = { reason: 'locked', required_task_id: 't1' };
    fetchMock.mockResolvedValueOnce(envelope(403, data));

    const err = await apiRequest('/api/v1/x').catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(403);
    expect((err as ApiError).message).toBe('locked');
    expect((err as ApiError).data).toEqual(data);
  });

  it('leaves data undefined when the envelope data is null', async () => {
    fetchMock.mockResolvedValueOnce(envelope(404, null, 'nope'));

    const err = await apiRequest('/api/v1/x').catch((e: unknown) => e);

    expect((err as ApiError).data).toBeUndefined();
  });
});
