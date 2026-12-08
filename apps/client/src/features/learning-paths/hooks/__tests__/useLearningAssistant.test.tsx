import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { StrictMode, type ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../../api/learningPathsApi';
import { useLearningAssistant } from '../useLearningAssistant';

const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider
    client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}
  >
    {children}
  </QueryClientProvider>
);

const reply = (content: string) => ({ role: 'assistant' as const, content });

afterEach(() => vi.restoreAllMocks());

const mountReady = async (
  getDraft?: () => { language: string; code: string },
  chat = vi.spyOn(learningPathsApi, 'chatWithAssistant').mockResolvedValue(reply('Intro')),
) => {
  const hook = renderHook(() => useLearningAssistant({ pathId: 3, taskId: 9, getDraft }), {
    wrapper,
  });
  await waitFor(() => expect(hook.result.current.status).toBe('ready'));
  return { ...hook, chat };
};

describe('useLearningAssistant', () => {
  it('starts initializing and asks for the task introduction', async () => {
    const chat = vi.spyOn(learningPathsApi, 'chatWithAssistant').mockResolvedValue(reply('Intro'));
    const { result } = renderHook(() => useLearningAssistant({ pathId: 3, taskId: 9 }), {
      wrapper,
    });
    expect(result.current.status).toBe('initializing');
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(chat).toHaveBeenCalledTimes(1);
    expect(chat).toHaveBeenCalledWith(3, 9, { messages: [] });
    expect(result.current.messages).toMatchObject([{ role: 'assistant', content: 'Intro' }]);
  });

  it('asks for the introduction once in strict mode', async () => {
    const chat = vi.spyOn(learningPathsApi, 'chatWithAssistant').mockResolvedValue(reply('Intro'));
    const strict = ({ children }: { children: ReactNode }) => (
      <StrictMode>{wrapper({ children })}</StrictMode>
    );
    const { result } = renderHook(() => useLearningAssistant({ pathId: 3, taskId: 9 }), {
      wrapper: strict,
    });
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(chat).toHaveBeenCalledTimes(1);
    expect(result.current.messages).toHaveLength(1);
  });

  it('sends a question with the history and the code', async () => {
    const { result, chat } = await mountReady(() => ({ language: 'go', code: 'func f() {}' }));
    chat.mockResolvedValueOnce(reply('Answer'));
    act(() => result.current.send('  Why?  ', true));
    expect(result.current.status).toBe('sending');
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(chat).toHaveBeenLastCalledWith(3, 9, {
      messages: [
        { role: 'assistant', content: 'Intro' },
        { role: 'user', content: 'Why?' },
      ],
      code: 'func f() {}',
      language: 'go',
    });
    expect(result.current.messages.map((m) => m.content)).toEqual(['Intro', 'Why?', 'Answer']);
  });

  it('sends the language with the introduction request', async () => {
    const chat = vi.spyOn(learningPathsApi, 'chatWithAssistant').mockResolvedValue(reply('Intro'));
    await mountReady(() => ({ language: 'csharp', code: 'x' }), chat);
    expect(chat).toHaveBeenCalledWith(3, 9, { messages: [], language: 'csharp' });
  });
  it('leaves the code out but keeps the language when asked to', async () => {
    const { result, chat } = await mountReady(() => ({ language: 'go', code: 'secret' }));
    chat.mockResolvedValueOnce(reply('A'));
    act(() => result.current.send('hi', false));
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(chat.mock.lastCall?.[2]).toEqual({
      messages: [
        { role: 'assistant', content: 'Intro' },
        { role: 'user', content: 'hi' },
      ],
      language: 'go',
    });
  });

  it('shows responding while the request runs', async () => {
    const { result, chat } = await mountReady();
    let finish: (m: ReturnType<typeof reply>) => void = () => undefined;
    chat.mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    act(() => result.current.send('q', false));
    await waitFor(() => expect(result.current.status).toBe('responding'));
    act(() => finish(reply('done')));
    await waitFor(() => expect(result.current.status).toBe('ready'));
  });

  it('ignores a second send while a request runs', async () => {
    const { result, chat } = await mountReady();
    let finish: (m: ReturnType<typeof reply>) => void = () => undefined;
    chat.mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    act(() => {
      result.current.send('first', false);
      result.current.send('second', false);
    });
    await waitFor(() => expect(result.current.status).toBe('responding'));
    act(() => result.current.send('third', false));
    expect(chat).toHaveBeenCalledTimes(2); // introduction + first
    act(() => finish(reply('done')));
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(result.current.messages.filter((m) => m.role === 'user')).toHaveLength(1);
  });

  it('ignores blank text', async () => {
    const { result, chat } = await mountReady();
    act(() => result.current.send('   ', false));
    expect(chat).toHaveBeenCalledTimes(1);
    expect(result.current.status).toBe('ready');
  });

  it('keeps the learner message on failure and retries it', async () => {
    const { result, chat } = await mountReady();
    chat.mockRejectedValueOnce(
      new ApiError('The learning assistant could not answer. Try again', 502),
    );
    act(() => result.current.send('q', false));
    await waitFor(() => expect(result.current.status).toBe('error'));
    expect(result.current.error).toBe('The learning assistant could not answer. Try again');
    expect(result.current.messages.map((m) => m.content)).toEqual(['Intro', 'q']);

    chat.mockResolvedValueOnce(reply('Better'));
    act(() => result.current.retry());
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(result.current.error).toBeNull();
    expect(result.current.messages.map((m) => m.content)).toEqual(['Intro', 'q', 'Better']);
    // The retry sent the same question again, without a duplicate.
    expect(chat.mock.lastCall?.[2].messages.filter((m) => m.role === 'user')).toHaveLength(1);
  });

  it('retries a failed introduction', async () => {
    const chat = vi
      .spyOn(learningPathsApi, 'chatWithAssistant')
      .mockRejectedValueOnce(new ApiError('The learning assistant is not available right now', 503))
      .mockResolvedValueOnce(reply('Intro'));
    const { result } = renderHook(() => useLearningAssistant({ pathId: 3, taskId: 9 }), {
      wrapper,
    });
    await waitFor(() => expect(result.current.status).toBe('error'));
    expect(result.current.messages).toEqual([]);
    act(() => result.current.retry());
    expect(result.current.status).toBe('initializing');
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(chat).toHaveBeenLastCalledWith(3, 9, { messages: [] });
  });

  it('explains a network failure and an unexpected failure', async () => {
    const chat = vi
      .spyOn(learningPathsApi, 'chatWithAssistant')
      .mockRejectedValueOnce(new ApiError('Network error', 0, true));
    const first = renderHook(() => useLearningAssistant({ pathId: 3, taskId: 9 }), { wrapper });
    await waitFor(() => expect(first.result.current.status).toBe('error'));
    expect(first.result.current.error).toMatch(/could not reach the server/i);

    chat.mockRejectedValueOnce(new Error('boom'));
    const second = renderHook(() => useLearningAssistant({ pathId: 3, taskId: 9 }), { wrapper });
    await waitFor(() => expect(second.result.current.status).toBe('error'));
    expect(second.result.current.error).toBe('The assistant could not answer. Please try again.');
  });

  it('does not retry when there is nothing to retry', async () => {
    const { result, chat } = await mountReady();
    act(() => result.current.retry());
    expect(chat).toHaveBeenCalledTimes(1);
  });
});
