import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../learningPathsApi';

const envelope = (status: number, data: unknown = null, message = 'msg'): Response =>
  new Response(JSON.stringify({ success: status < 400, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

describe('learningPathsApi.chatWithAssistant', () => {
  const fetchMock = vi.fn<typeof fetch>();
  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });
  afterEach(() => vi.unstubAllGlobals());

  it('posts the conversation as JSON and returns the reply', async () => {
    fetchMock.mockResolvedValueOnce(
      envelope(200, { message: { role: 'assistant', content: 'Think about loops.' } }),
    );
    const body = {
      messages: [{ role: 'user' as const, content: 'help' }],
      code: 'x',
      language: 'go',
    };
    await expect(learningPathsApi.chatWithAssistant(4, 7, body)).resolves.toEqual({
      role: 'assistant',
      content: 'Think about loops.',
    });
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toBe('/api/v1/users/me/paths/4/tasks/7/assistant/chat');
    expect(init?.method).toBe('POST');
    expect(JSON.parse(String(init?.body))).toEqual(body);
    expect(init?.credentials).toBe('include');
  });

  it('turns an error envelope into an ApiError with the server message', async () => {
    fetchMock.mockResolvedValueOnce(
      envelope(503, null, 'The learning assistant is not available right now'),
    );
    await expect(learningPathsApi.chatWithAssistant(4, 7, { messages: [] })).rejects.toMatchObject({
      status: 503,
      message: 'The learning assistant is not available right now',
    });
  });

  it('rejects a reply with an unknown shape', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { message: { role: 'system', content: 'x' } }));
    await expect(learningPathsApi.chatWithAssistant(4, 7, { messages: [] })).rejects.toBeInstanceOf(
      ApiError,
    );
  });

  it('reports a network failure', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('failed'));
    await expect(learningPathsApi.chatWithAssistant(4, 7, { messages: [] })).rejects.toMatchObject({
      isNetworkError: true,
    });
  });
});
