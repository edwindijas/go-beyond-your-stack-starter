import { act, renderHook } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { useDrafts } from '../useDrafts';

describe('useDrafts', () => {
  it('starts on the reference language and keeps drafts', () => {
    const { result } = renderHook(() => useDrafts(['python', 'go'], 'go'));
    expect(result.current.language).toBe('go');
    act(() => result.current.edit('code'));
    act(() => result.current.switchLanguage('python'));
    expect(result.current.code).toBe('');
    act(() => result.current.switchLanguage('go'));
    expect(result.current.code).toBe('code');
  });

  it('loads a stored submission once', () => {
    const { result } = renderHook(() => useDrafts(['python', 'go'], 'python'));
    act(() => result.current.load('go', 'saved'));
    expect(result.current.language).toBe('go');
    expect(result.current.code).toBe('saved');
    act(() => result.current.edit('new'));
    act(() => result.current.load('go', 'saved'));
    expect(result.current.code).toBe('new');
  });
});
