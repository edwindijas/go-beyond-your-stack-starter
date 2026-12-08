import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../learningPathsApi';
import { questionFixture } from '../../schemas/__tests__/testdata/quizFixtures';

const envelope = (status: number, data: unknown = null, message = 'msg'): Response =>
  new Response(JSON.stringify({ success: status < 400, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

const submission = { id: 3, language: 'go', status: 'pending', created_at: '2026-01-01T00:00:00Z' };

describe('learningPathsApi submissions and language', () => {
  const fetchMock = vi.fn<typeof fetch>();
  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('submitCode posts language and code', async () => {
    fetchMock.mockResolvedValueOnce(envelope(201, submission));
    await expect(learningPathsApi.submitCode(4, 7, { language: 'go', code: 'x' })).resolves.toEqual(
      submission,
    );
    const [url, init] = fetchMock.mock.calls[0];
    expect(String(url)).toBe('/api/v1/users/me/paths/4/tasks/7/submissions');
    expect(init?.method).toBe('POST');
    expect(JSON.parse(String(init?.body))).toEqual({ language: 'go', code: 'x' });
  });

  it('getLatestSubmission returns the draft', async () => {
    const latest = { ...submission, code: 'x' };
    fetchMock.mockResolvedValueOnce(envelope(200, latest));
    await expect(learningPathsApi.getLatestSubmission(4, 7)).resolves.toEqual(latest);
    expect(String(fetchMock.mock.calls[0][0])).toBe(
      '/api/v1/users/me/paths/4/tasks/7/submissions/latest',
    );
  });

  it('getLatestSubmission returns null on 404', async () => {
    fetchMock.mockResolvedValueOnce(envelope(404));
    await expect(learningPathsApi.getLatestSubmission(4, 7)).resolves.toBeNull();
  });

  it('getLatestSubmission rethrows other errors', async () => {
    fetchMock.mockResolvedValueOnce(envelope(403, { current_task_id: 2 }));
    await expect(learningPathsApi.getLatestSubmission(4, 7)).rejects.toMatchObject({
      status: 403,
      data: { current_task_id: 2 },
    });
    fetchMock.mockResolvedValueOnce(envelope(200, { bad: true }));
    await expect(learningPathsApi.getLatestSubmission(4, 7)).rejects.toBeInstanceOf(ApiError);
  });

  it('getQuestion sends the language query parameter', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, questionFixture));
    await learningPathsApi.getQuestion(4, 7, 'c++');
    expect(String(fetchMock.mock.calls[0][0])).toBe(
      '/api/v1/users/me/paths/4/tasks/7/question?language=c%2B%2B',
    );
  });

  it('submitAnswer adds language to the body only when given', async () => {
    fetchMock.mockImplementation(async () =>
      envelope(200, { correct: false, explanation: 'e', task: null }),
    );
    await learningPathsApi.submitAnswer(4, 7, 'a', 'go');
    await learningPathsApi.submitAnswer(4, 7, 'a');
    expect(JSON.parse(String(fetchMock.mock.calls[0][1]?.body))).toEqual({
      option_id: 'a',
      language: 'go',
    });
    expect(JSON.parse(String(fetchMock.mock.calls[1][1]?.body))).toEqual({ option_id: 'a' });
  });
});
