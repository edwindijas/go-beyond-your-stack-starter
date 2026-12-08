import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { learningPathsApi } from '../learningPathsApi';

describe('learningPathsApi.chatAboutPath', () => {
  const fetchMock = vi.fn<typeof fetch>();
  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });
  afterEach(() => vi.unstubAllGlobals());

  it('posts only the messages to the skill endpoint', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          success: true,
          message: 'ok',
          data: { message: { role: 'assistant', content: 'Hi' } },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    );
    const messages = [{ role: 'user' as const, content: 'q' }];
    await expect(learningPathsApi.chatAboutPath(5, messages)).resolves.toEqual({
      role: 'assistant',
      content: 'Hi',
    });
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    expect(String(url)).toBe('/api/v1/learning-paths/5/assistant/chat');
    expect(JSON.parse(String(init?.body))).toEqual({ messages });
  });
});
