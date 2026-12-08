import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { learningPathsApi } from '../../api/learningPathsApi';
import type { Verdict } from '../../schemas/quizSchemas';
import { learningPathsKeys } from '../learningPathsKeys';
import { useQuestion } from '../useQuestion';
import { useSubmitAnswer } from '../useSubmitAnswer';

const setup = () => {
  const client = new QueryClient();
  const spy = vi.spyOn(client, 'invalidateQueries');
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  return { spy, wrapper };
};

afterEach(() => vi.restoreAllMocks());

describe('useQuestion', () => {
  it('loads the question', async () => {
    const question = {
      question: 'Q',
      options: [
        { id: 'a', code: 'x' },
        { id: 'b', code: 'y' },
      ],
    };
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    const { wrapper } = setup();
    const { result } = renderHook(() => useQuestion(4, 7), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual(question);
  });

  it('does not retry a failed request', async () => {
    const fn = vi.spyOn(learningPathsApi, 'getQuestion').mockRejectedValue(new Error('boom'));
    const { wrapper } = setup();
    const { result } = renderHook(() => useQuestion(4, 7), { wrapper });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(fn).toHaveBeenCalledTimes(1);
  });

  it('stays idle without ids', () => {
    const fn = vi.spyOn(learningPathsApi, 'getQuestion');
    const { wrapper } = setup();
    renderHook(() => useQuestion(null, null), { wrapper });
    expect(fn).not.toHaveBeenCalled();
  });
});

describe('useSubmitAnswer', () => {
  const run = async (verdict: Verdict) => {
    vi.spyOn(learningPathsApi, 'submitAnswer').mockResolvedValue(verdict);
    const { spy, wrapper } = setup();
    const { result } = renderHook(() => useSubmitAnswer(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, optionId: 'a' });
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    return spy.mock.calls.map((c) => c[0]?.queryKey);
  };

  it('invalidates related keys and the dashboard on a correct verdict', async () => {
    const keys = await run({ correct: true, explanation: 'e', task: null });
    expect(keys).toContainEqual(learningPathsKeys.overview(4));
    expect(keys).toContainEqual(learningPathsKeys.userPaths);
    expect(keys).toContainEqual(learningPathsKeys.tasks(4));
    expect(keys).toContainEqual(learningPathsKeys.progress(4));
    expect(keys).toContainEqual(learningPathsKeys.taskOverviews(4));
    expect(keys).toContainEqual(learningPathsKeys.dashboard);
  });

  it('invalidates nothing on an incorrect verdict', async () => {
    expect(await run({ correct: false, explanation: 'e', task: null })).toEqual([]);
  });

  it('exposes the error and does not invalidate when the call fails', async () => {
    vi.spyOn(learningPathsApi, 'submitAnswer').mockRejectedValue(new Error('boom'));
    const { spy, wrapper } = setup();
    const { result } = renderHook(() => useSubmitAnswer(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, optionId: 'a' });
    });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(spy).not.toHaveBeenCalled();
  });
});
