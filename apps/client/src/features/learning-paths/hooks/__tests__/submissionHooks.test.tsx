import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../../api/learningPathsApi';
import { learningPathsKeys } from '../learningPathsKeys';
import { useLatestSubmission } from '../useLatestSubmission';
import { useQuestion } from '../useQuestion';
import { useSubmitAnswer } from '../useSubmitAnswer';
import { useSubmitCode } from '../useSubmitCode';

const setup = () => {
  const client = new QueryClient();
  const spy = vi.spyOn(client, 'invalidateQueries');
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  return { spy, wrapper };
};

const sub = { id: 1, language: 'go', status: 'pending' as const, created_at: 't' };

afterEach(() => vi.restoreAllMocks());

describe('useLatestSubmission', () => {
  it('returns the draft', async () => {
    const latest = { ...sub, code: 'x' };
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(latest);
    const { wrapper } = setup();
    const { result } = renderHook(() => useLatestSubmission(4, 7), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual(latest);
  });

  it('treats "no draft" as success with null', async () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(null);
    const { wrapper } = setup();
    const { result } = renderHook(() => useLatestSubmission(4, 7), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toBeNull();
    expect(result.current.isError).toBe(false);
  });

  it('stays idle without ids', () => {
    const fn = vi.spyOn(learningPathsApi, 'getLatestSubmission');
    const { wrapper } = setup();
    renderHook(() => useLatestSubmission(null, null), { wrapper });
    expect(fn).not.toHaveBeenCalled();
  });
});

describe('useSubmitCode', () => {
  it('refreshes the latest submission on success', async () => {
    const fn = vi.spyOn(learningPathsApi, 'submitCode').mockResolvedValue(sub);
    const { spy, wrapper } = setup();
    const { result } = renderHook(() => useSubmitCode(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, language: 'go', code: 'x' });
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(fn).toHaveBeenCalledWith(4, 7, { language: 'go', code: 'x' });
    expect(spy.mock.calls.map((c) => c[0]?.queryKey)).toContainEqual(
      learningPathsKeys.latestSubmission(4, 7),
    );
  });

  it('invalidates the task overview after a 403', async () => {
    vi.spyOn(learningPathsApi, 'submitCode').mockRejectedValue(
      new ApiError('locked', 403, false, { current_task_id: 2 }),
    );
    const { spy, wrapper } = setup();
    const { result } = renderHook(() => useSubmitCode(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, language: 'go', code: 'x' });
    });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(spy.mock.calls.map((c) => c[0]?.queryKey)).toEqual([learningPathsKeys.taskOverviews(4)]);
  });

  it('does not invalidate after other errors', async () => {
    vi.spyOn(learningPathsApi, 'submitCode').mockRejectedValue(new ApiError('bad', 422));
    const { spy, wrapper } = setup();
    const { result } = renderHook(() => useSubmitCode(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, language: 'go', code: 'x' });
    });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(spy).not.toHaveBeenCalled();
  });
});

describe('useSubmitAnswer with language and 403', () => {
  it('passes the language and invalidates the overview on 403', async () => {
    const fn = vi
      .spyOn(learningPathsApi, 'submitAnswer')
      .mockRejectedValue(new ApiError('locked', 403, false, { current_task_id: 2 }));
    const { spy, wrapper } = setup();
    const { result } = renderHook(() => useSubmitAnswer(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, optionId: 'a', language: 'go' });
    });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(fn).toHaveBeenCalledWith(4, 7, 'a', 'go');
    expect(spy.mock.calls.map((c) => c[0]?.queryKey)).toEqual([learningPathsKeys.taskOverviews(4)]);
  });
});

describe('useQuestion language', () => {
  it('passes the language and keys the query by it', async () => {
    const fn = vi
      .spyOn(learningPathsApi, 'getQuestion')
      .mockResolvedValue({ question: 'Q', options: [] } as never);
    const { wrapper } = setup();
    const { result } = renderHook(() => useQuestion(4, 7, 'go'), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(fn).toHaveBeenCalledWith(4, 7, 'go');
    expect(learningPathsKeys.question(4, 7, 'go')).not.toEqual(
      learningPathsKeys.question(4, 7, 'java'),
    );
  });
});
