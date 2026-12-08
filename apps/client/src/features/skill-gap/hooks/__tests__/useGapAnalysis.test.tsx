import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react';
import { skillGapApi } from '../../api/skillGapApi';
import { gapAnalysisOptions, useGapAnalysis } from '../useGapAnalysis';

const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
);

afterEach(() => vi.restoreAllMocks());

describe('gapAnalysisOptions', () => {
  it('marks data stale, refetches on mount and does not retry', () => {
    const options = gapAnalysisOptions(7);
    expect(options.staleTime).toBe(0);
    expect(options.refetchOnMount).toBe('always');
    expect(options.retry).toBe(false);
    expect(options.enabled).toBe(true);
  });

  it('is disabled without a target', () => {
    expect(gapAnalysisOptions(undefined).enabled).toBe(false);
  });
});

describe('useGapAnalysis', () => {
  it('does not request without a target', async () => {
    const spy = vi.spyOn(skillGapApi, 'getGapAnalysis');
    const { result } = renderHook(() => useGapAnalysis(undefined), { wrapper });
    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(spy).not.toHaveBeenCalled();
    expect(result.current.fetchStatus).toBe('idle');
  });

  it('requests the analysis when a target is given', async () => {
    const spy = vi.spyOn(skillGapApi, 'getGapAnalysis').mockRejectedValue(new Error('boom'));
    const { result } = renderHook(() => useGapAnalysis(7), { wrapper });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(spy).toHaveBeenCalledWith(7);
    expect(spy).toHaveBeenCalledTimes(1);
  });
});
