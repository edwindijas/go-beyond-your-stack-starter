import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../../api/learningPathsApi';
import {
  overviewFixture,
  startResultFixture,
  taskOverviewFixture,
} from '../../schemas/__tests__/testdata/overviewFixtures';
import { learningPathsKeys } from '../learningPathsKeys';
import { useOverview } from '../useOverview';
import { usePreview } from '../usePreview';
import { useStartPath } from '../useStartPath';
import { useTaskOverview } from '../useTaskOverview';

const setup = () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  return { client, wrapper };
};

afterEach(() => {
  vi.restoreAllMocks();
});

describe('useOverview', () => {
  it('returns the overview data', async () => {
    const spy = vi.spyOn(learningPathsApi, 'getOverview').mockResolvedValue(overviewFixture);
    const { client, wrapper } = setup();
    const { result } = renderHook(() => useOverview(4), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual(overviewFixture);
    expect(spy).toHaveBeenCalledWith(4);
    expect(client.getQueryData(learningPathsKeys.overview(4))).toEqual(overviewFixture);
  });

  it('does not fetch when the id is null', () => {
    const spy = vi.spyOn(learningPathsApi, 'getOverview');
    const { wrapper } = setup();
    const { result } = renderHook(() => useOverview(null), { wrapper });
    expect(result.current.fetchStatus).toBe('idle');
    expect(spy).not.toHaveBeenCalled();
  });

  it('exposes an ApiError with its status', async () => {
    vi.spyOn(learningPathsApi, 'getOverview').mockRejectedValue(new ApiError('Not found', 404));
    const { wrapper } = setup();
    const { result } = renderHook(() => useOverview(4), { wrapper });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(result.current.error).toBeInstanceOf(ApiError);
    expect((result.current.error as ApiError).status).toBe(404);
  });
});

describe('usePreview', () => {
  it('returns the preview data', async () => {
    const preview = { ...overviewFixture, path: null, action: 'start' as const };
    const spy = vi.spyOn(learningPathsApi, 'getPreview').mockResolvedValue(preview);
    const { wrapper } = setup();
    const { result } = renderHook(() => usePreview(2), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data?.action).toBe('start');
    expect(spy).toHaveBeenCalledWith(2);
  });

  it('is idle for a null skill id and surfaces errors', async () => {
    const spy = vi
      .spyOn(learningPathsApi, 'getPreview')
      .mockRejectedValue(new ApiError('bad', 422));
    const { wrapper } = setup();
    const idle = renderHook(() => usePreview(null), { wrapper });
    expect(idle.result.current.fetchStatus).toBe('idle');
    expect(spy).not.toHaveBeenCalled();
    const { result } = renderHook(() => usePreview(2), { wrapper });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(result.current.error?.message).toBe('bad');
  });
});

describe('useTaskOverview', () => {
  it('returns the task overview', async () => {
    const spy = vi
      .spyOn(learningPathsApi, 'getTaskOverview')
      .mockResolvedValue(taskOverviewFixture);
    const { wrapper } = setup();
    const { result } = renderHook(() => useTaskOverview(4, 7), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual(taskOverviewFixture);
    expect(spy).toHaveBeenCalledWith(4, 7);
  });

  it('stays idle when either id is null and maps 404 errors', async () => {
    const spy = vi
      .spyOn(learningPathsApi, 'getTaskOverview')
      .mockRejectedValue(new ApiError('Not found', 404));
    const { wrapper } = setup();
    const idle = renderHook(() => useTaskOverview(4, null), { wrapper });
    expect(idle.result.current.fetchStatus).toBe('idle');
    expect(spy).not.toHaveBeenCalled();
    const { result } = renderHook(() => useTaskOverview(4, 99), { wrapper });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect((result.current.error as ApiError).status).toBe(404);
  });
});

describe('useStartPath', () => {
  it('starts the path and invalidates user paths, overview and preview', async () => {
    const spy = vi.spyOn(learningPathsApi, 'startPath').mockResolvedValue(startResultFixture);
    const { client, wrapper } = setup();
    const invalidate = vi.spyOn(client, 'invalidateQueries');
    const { result } = renderHook(() => useStartPath(), { wrapper });
    await act(async () => {
      result.current.mutate(2);
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(spy).toHaveBeenCalledWith(2);
    expect(result.current.data).toEqual(startResultFixture);
    const keys = invalidate.mock.calls.map((c) => c[0]?.queryKey);
    expect(keys).toContainEqual(learningPathsKeys.userPaths);
    expect(keys).toContainEqual(learningPathsKeys.overview(startResultFixture.path.id));
    expect(keys).toContainEqual(learningPathsKeys.preview(2));
  });

  it('exposes the error and does not invalidate when start fails', async () => {
    vi.spyOn(learningPathsApi, 'startPath').mockRejectedValue(
      new ApiError('Nothing to learn', 422),
    );
    const { client, wrapper } = setup();
    const invalidate = vi.spyOn(client, 'invalidateQueries');
    const { result } = renderHook(() => useStartPath(), { wrapper });
    await act(async () => {
      result.current.mutate(2);
    });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect((result.current.error as ApiError).status).toBe(422);
    expect(invalidate).not.toHaveBeenCalled();
  });
});
