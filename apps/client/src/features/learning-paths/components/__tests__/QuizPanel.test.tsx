import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import type { Verdict } from '../../schemas/quizSchemas';
import { QuizPanel, type QuizPanelProps } from '../QuizPanel';

const question = {
  question: 'Which one?',
  options: [
    { id: 'a', code: 'code-a' },
    { id: 'b', code: 'code-b' },
  ],
};

const incorrect: Verdict = { correct: false, explanation: 'Because A.', task: null };
const correct: Verdict = { correct: true, explanation: 'Because B.', task: null };

const setup = (props: Partial<QuizPanelProps> = {}) => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <ThemeProvider theme={theme}>
        <MemoryRouter>
          <QuizPanel pathId={4} taskId={7} nextTaskId={8} completed={false} {...props} />
        </MemoryRouter>
      </ThemeProvider>
    </QueryClientProvider>,
  );
};

afterEach(() => vi.restoreAllMocks());

describe('QuizPanel', () => {
  it('shows a loading state, then the options with code', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    setup();
    expect(screen.getByText(/Loading question/)).toBeInTheDocument();
    expect(await screen.findAllByRole('radio')).toHaveLength(2);
    expect(screen.getByText('code-a')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Submit Answer' })).toBeDisabled();
  });

  it('shows the error and retries loading', async () => {
    const spy = vi
      .spyOn(learningPathsApi, 'getQuestion')
      .mockRejectedValueOnce(new Error('boom'))
      .mockResolvedValue(question);
    setup();
    expect(await screen.findByText('boom')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findAllByRole('radio')).toHaveLength(2);
    expect(spy).toHaveBeenCalledTimes(2);
  });

  it('submits the selected option and offers Try again after a wrong answer', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    const submit = vi.spyOn(learningPathsApi, 'submitAnswer').mockResolvedValue(incorrect);
    setup();
    await userEvent.click((await screen.findAllByRole('radio'))[0]);
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
    expect(submit).toHaveBeenCalledWith(4, 7, 'a');
    expect(await screen.findByText('Because A.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    const radios = screen.getAllByRole('radio');
    expect(
      radios.every((r) => !(r as HTMLInputElement).checked && !(r as HTMLInputElement).disabled),
    ).toBe(true);
    expect(screen.queryByText('Because A.')).not.toBeInTheDocument();
  });

  it('disables inputs while submitting', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    let resolve: (v: Verdict) => void = () => {};
    vi.spyOn(learningPathsApi, 'submitAnswer').mockReturnValue(
      new Promise<Verdict>((r) => {
        resolve = r;
      }),
    );
    setup();
    await userEvent.click((await screen.findAllByRole('radio'))[1]);
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
    expect(await screen.findByText(/Checking your answer/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Submit Answer' })).toBeDisabled();
    screen.getAllByRole('radio').forEach((r) => expect(r).toBeDisabled());
    resolve(incorrect);
    await screen.findByText('Because A.');
  });

  it('keeps the selection and allows resubmitting after a failure', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    const submit = vi
      .spyOn(learningPathsApi, 'submitAnswer')
      .mockRejectedValueOnce(new Error('network down'))
      .mockResolvedValue(incorrect);
    setup();
    await userEvent.click((await screen.findAllByRole('radio'))[1]);
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('network down');
    expect(screen.getAllByRole('radio')[1]).toBeChecked();
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(2));
  });

  it('shows success, calls onSolved and links to the next task', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    vi.spyOn(learningPathsApi, 'submitAnswer').mockResolvedValue(correct);
    const onSolved = vi.fn();
    setup({ onSolved });
    await userEvent.click((await screen.findAllByRole('radio'))[1]);
    await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
    expect(await screen.findByText('Because B.')).toBeInTheDocument();
    expect(onSolved).toHaveBeenCalledTimes(1);
    expect(screen.getByRole('link', { name: 'Next task' })).toHaveAttribute(
      'href',
      '/learning-path/user/4/task/8',
    );
    expect(screen.getByRole('button', { name: 'Submit Answer' })).toBeDisabled();
  });

  it('links back to the path when no next task exists and the task is completed', async () => {
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue(question);
    setup({ completed: true, nextTaskId: null });
    expect(await screen.findByRole('link', { name: 'Back to path' })).toHaveAttribute(
      'href',
      '/learning-path/user/4',
    );
    screen.getAllByRole('radio').forEach((r) => expect(r).toBeDisabled());
  });
});
