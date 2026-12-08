import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { learningPathsApi } from '../../api/learningPathsApi';
import type { TaskOverview } from '../../schemas/overviewSchemas';
import { learningPathsKeys } from '../learningPathsKeys';
import { useSetTaskCompleted } from '../useSetTaskCompleted';

describe('useSetTaskCompleted', () => {
  it('invalidates overview, user paths and task keys after success', async () => {
    vi.spyOn(learningPathsApi, 'setTaskCompleted').mockResolvedValue({} as TaskOverview);
    const client = new QueryClient();
    const spy = vi.spyOn(client, 'invalidateQueries');
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    const { result } = renderHook(() => useSetTaskCompleted(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, completed: true });
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    const keys = spy.mock.calls.map((c) => c[0]?.queryKey);
    expect(keys).toContainEqual(learningPathsKeys.overview(4));
    expect(keys).toContainEqual(learningPathsKeys.userPaths);
    expect(keys).toContainEqual(learningPathsKeys.tasks(4));
    expect(keys).toContainEqual(learningPathsKeys.taskOverviews(4));
    expect(keys).toContainEqual(learningPathsKeys.progress(4));
  });

  it('does not invalidate and exposes the error when the call fails', async () => {
    vi.spyOn(learningPathsApi, 'setTaskCompleted').mockRejectedValue(new Error('boom'));
    const client = new QueryClient();
    const spy = vi.spyOn(client, 'invalidateQueries');
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    const { result } = renderHook(() => useSetTaskCompleted(), { wrapper });
    await act(async () => {
      result.current.mutate({ pathId: 4, taskId: 7, completed: false });
    });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(result.current.error?.message).toBe('boom');
    expect(spy).not.toHaveBeenCalled();
  });
});
