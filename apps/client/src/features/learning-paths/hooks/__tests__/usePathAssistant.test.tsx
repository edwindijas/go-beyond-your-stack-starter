import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../../api/learningPathsApi';
import { usePathAssistant } from '../usePathAssistant';

vi.mock('../../api/learningPathsApi', () => ({ learningPathsApi: { chatAboutPath: vi.fn() } }));
const chat = vi.mocked(learningPathsApi.chatAboutPath);

const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
);

beforeEach(() => vi.resetAllMocks());

describe('usePathAssistant', () => {
  it('asks for the summary first, then keeps the history for follow-ups', async () => {
    chat
      .mockResolvedValueOnce({ role: 'assistant', content: 'Summary' })
      .mockResolvedValueOnce({ role: 'assistant', content: 'Answer' });
    const { result } = renderHook(() => usePathAssistant(5), { wrapper });
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(chat).toHaveBeenNthCalledWith(1, 5, []);
    act(() => result.current.send('What first?'));
    await waitFor(() => expect(result.current.messages).toHaveLength(3));
    expect(chat).toHaveBeenNthCalledWith(2, 5, [
      { role: 'assistant', content: 'Summary' },
      { role: 'user', content: 'What first?' },
    ]);
    expect(result.current.messages.map((m) => m.content)).toEqual([
      'Summary',
      'What first?',
      'Answer',
    ]);
  });

  it('reports a failed summary and retries it', async () => {
    chat
      .mockRejectedValueOnce(new ApiError('The learning assistant is not available right now', 503))
      .mockResolvedValueOnce({ role: 'assistant', content: 'Summary' });
    const { result } = renderHook(() => usePathAssistant(5), { wrapper });
    await waitFor(() => expect(result.current.status).toBe('error'));
    expect(result.current.error).toBe('The learning assistant is not available right now');
    act(() => result.current.retry());
    await waitFor(() => expect(result.current.status).toBe('ready'));
    expect(result.current.messages).toHaveLength(1);
  });

  it('ignores blank questions', async () => {
    chat.mockResolvedValue({ role: 'assistant', content: 'Summary' });
    const { result } = renderHook(() => usePathAssistant(5), { wrapper });
    await waitFor(() => expect(result.current.status).toBe('ready'));
    act(() => result.current.send('   '));
    expect(chat).toHaveBeenCalledTimes(1);
  });
});
