import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../learningPathsApi';
import {
  overviewFixture,
  startResultFixture,
  taskOverviewFixture,
  progressFixture,
  taskFixture,
} from '../../schemas/__tests__/testdata/overviewFixtures';

const envelope = (status: number, data: unknown = null, message = 'msg'): Response =>
  new Response(JSON.stringify({ success: status < 400, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('learningPathsApi overview calls', () => {
  const fetchMock = vi.fn<typeof fetch>();

  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const lastCall = () => {
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    return { url: String(url), init };
  };

  it('getOverview requests the overview URL and parses data', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, overviewFixture));
    await expect(learningPathsApi.getOverview(4)).resolves.toEqual(overviewFixture);
    expect(lastCall().url).toBe('/api/v1/users/me/paths/4/overview');
    expect(lastCall().init?.method).toBe('GET');
  });

  it('getPreview passes the skill id as a query parameter', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { ...overviewFixture, path: null }));
    await learningPathsApi.getPreview(2);
    expect(lastCall().url).toBe('/api/v1/users/me/paths/preview?skill_id=2');
  });

  it('listTasks and getProgress parse their payloads', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, [taskFixture]));
    await expect(learningPathsApi.listTasks(4)).resolves.toEqual([taskFixture]);
    expect(lastCall().url).toBe('/api/v1/users/me/paths/4/tasks');

    fetchMock.mockResolvedValueOnce(
      envelope(200, { progress: progressFixture, stage: 'basic', next_task_id: 7 }),
    );
    await expect(learningPathsApi.getProgress(4)).resolves.toMatchObject({ next_task_id: 7 });
    expect(String(fetchMock.mock.calls[1]?.[0])).toBe('/api/v1/users/me/paths/4/progress');
  });

  it('getTaskOverview requests the task overview URL', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, taskOverviewFixture));
    await expect(learningPathsApi.getTaskOverview(4, 7)).resolves.toEqual(taskOverviewFixture);
    expect(lastCall().url).toBe('/api/v1/users/me/paths/4/tasks/7/overview');
  });

  it('startPath posts the target skill id', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, startResultFixture));
    await expect(learningPathsApi.startPath(2)).resolves.toEqual(startResultFixture);
    expect(lastCall().init?.method).toBe('POST');
    expect(lastCall().init?.body).toBe('{"target_skill_id":2}');
  });

  it('setTaskCompleted sends a PUT with the completed flag', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, taskOverviewFixture));
    await learningPathsApi.setTaskCompleted(4, 7, true);
    expect(lastCall().url).toBe('/api/v1/users/me/paths/4/tasks/7');
    expect(lastCall().init?.method).toBe('PUT');
    expect(lastCall().init?.body).toBe('{"completed":true}');
  });

  it('throws an ApiError for a malformed 200 response', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { nope: true }));
    const err = await learningPathsApi.getOverview(4).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).message).toBe('Unexpected response from the server');
  });

  it.each([404, 422, 500])('maps a %i envelope to an ApiError with that status', async (status) => {
    fetchMock.mockResolvedValueOnce(envelope(status, null, 'server said no'));
    const err = await learningPathsApi.getOverview(4).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(status);
    expect((err as ApiError).message).toBe('server said no');
  });

  it('maps a network failure to an ApiError', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('offline'));
    await expect(learningPathsApi.getTaskOverview(4, 7)).rejects.toBeInstanceOf(ApiError);
  });
});
