import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import type { Verdict } from '../../schemas/quizSchemas';
import { QuizModal } from '../QuizModal';

const question = {
  question: 'Which one?',
  options: [
    { id: 'a', code: 'code-a' },
    { id: 'b', code: 'code-b' },
  ],
};

const setup = (onClose = vi.fn()) => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <ThemeProvider theme={theme}>
        <MemoryRouter>
          <QuizModal
            open
            onClose={onClose}
            pathId={4}
            taskId={7}
            nextTaskId={8}
            completed={false}
          />
        </MemoryRouter>
      </ThemeProvider>
    </QueryClientProvider>,
  );
  return onClose;
};

afterEach(() => vi.restoreAllMocks());

describe('QuizModal', () => {
  it('closes from Close, Escape and the backdrop when idle', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    const onClose = setup();
    await screen.findAllByRole('radio');
    await userEvent.click(screen.getByRole('button', { name: 'Close' }));
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
    fireEvent.click(screen.getByTestId('modal-backdrop'));
    expect(onClose).toHaveBeenCalledTimes(3);
  });

  it('blocks every close path while a submission is pending', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    let resolve: (v: Verdict) => void = () => {};
    vi.spyOn(learningPathsApi, 'submitAnswer').mockReturnValue(
      new Promise<Verdict>((r) => {
        resolve = r;
      }),
    );
    const onClose = setup();
    await userEvent.click((await screen.findAllByRole('radio'))[0]);
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));

    expect(await screen.findByText(/Checking your answer/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Close' })).toBeDisabled();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
    fireEvent.click(screen.getByTestId('modal-backdrop'));
    expect(onClose).not.toHaveBeenCalled();

    resolve({ correct: false, explanation: 'Because A.', task: null });
    expect(await screen.findByText('Because A.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Close' })).toBeEnabled();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
