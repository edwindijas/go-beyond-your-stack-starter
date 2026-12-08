import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../learningPathsApi';
import {
  correctVerdictFixture,
  incorrectVerdictFixture,
  questionFixture,
} from '../../schemas/__tests__/testdata/quizFixtures';

const envelope = (status: number, data: unknown = null, message = 'msg'): Response =>
  new Response(JSON.stringify({ success: status < 400, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('learningPathsApi quiz calls', () => {
  const fetchMock = vi.fn<typeof fetch>();
  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('getQuestion requests the question URL and parses data', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, questionFixture));
    await expect(learningPathsApi.getQuestion(4, 7)).resolves.toEqual(questionFixture);
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toBe('/api/v1/users/me/paths/4/tasks/7/question');
    expect(init?.method).toBe('GET');
  });

  it('getQuestion rejects a malformed payload', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { question: 'q' }));
    await expect(learningPathsApi.getQuestion(4, 7)).rejects.toBeInstanceOf(ApiError);
  });

  it('submitAnswer posts option_id and parses both verdicts', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, incorrectVerdictFixture));
    await expect(learningPathsApi.submitAnswer(4, 7, 'b')).resolves.toEqual(
      incorrectVerdictFixture,
    );
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toBe('/api/v1/users/me/paths/4/tasks/7/answer');
    expect(init?.method).toBe('POST');
    expect(JSON.parse(String(init?.body))).toEqual({ option_id: 'b' });

    fetchMock.mockResolvedValueOnce(envelope(200, correctVerdictFixture));
    await expect(learningPathsApi.submitAnswer(4, 7, 'a')).resolves.toEqual(correctVerdictFixture);
  });

  it('submitAnswer surfaces a 422 as ApiError', async () => {
    fetchMock.mockResolvedValueOnce(envelope(422, null, 'option_id is not an option'));
    await expect(learningPathsApi.submitAnswer(4, 7, 'z')).rejects.toMatchObject({ status: 422 });
  });
});
