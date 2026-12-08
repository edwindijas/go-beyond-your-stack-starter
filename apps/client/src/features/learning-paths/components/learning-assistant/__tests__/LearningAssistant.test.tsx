import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { theme } from '@/theme';
import { learningPathsApi } from '../../../api/learningPathsApi';
import { LearningAssistant } from '../LearningAssistant';

const renderAssistant = (getDraft?: () => { language: string; code: string }) =>
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}
      >
        <LearningAssistant pathId={3} taskId={9} getDraft={getDraft} />
      </QueryClientProvider>
    </ThemeProvider>,
  );

const reply = (content: string) => ({ role: 'assistant' as const, content });

afterEach(() => vi.restoreAllMocks());

describe('LearningAssistant', () => {
  it('shows the typing indicator, then the introduction', async () => {
    vi.spyOn(learningPathsApi, 'chatWithAssistant').mockResolvedValue(
      reply("Let's understand it."),
    );
    renderAssistant();
    expect(screen.getByRole('status')).toBeInTheDocument();
    expect(screen.getByLabelText('Message to the assistant')).toBeDisabled();
    expect(await screen.findByText("Let's understand it.")).toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(screen.getByLabelText('Message to the assistant')).toBeEnabled();
  });

  it('answers follow-up questions and remembers the conversation', async () => {
    const chat = vi
      .spyOn(learningPathsApi, 'chatWithAssistant')
      .mockResolvedValueOnce(reply('Intro'))
      .mockResolvedValueOnce(reply('A loop repeats work.'));
    renderAssistant(() => ({ language: 'python', code: 'for i in x: pass' }));
    await screen.findByText('Intro');
    await userEvent.type(
      screen.getByLabelText('Message to the assistant'),
      'What is a loop?{Enter}',
    );
    expect(await screen.findByText('A loop repeats work.')).toBeInTheDocument();
    expect(screen.getByText('What is a loop?')).toBeInTheDocument();
    expect(chat).toHaveBeenLastCalledWith(3, 9, {
      messages: [
        { role: 'assistant', content: 'Intro' },
        { role: 'user', content: 'What is a loop?' },
      ],
      code: 'for i in x: pass',
      language: 'python',
    });
    expect(screen.getAllByRole('listitem')).toHaveLength(3);
  });

  it('blocks a second message until the answer arrives', async () => {
    let finish: (m: ReturnType<typeof reply>) => void = () => undefined;
    const chat = vi
      .spyOn(learningPathsApi, 'chatWithAssistant')
      .mockResolvedValueOnce(reply('Intro'))
      .mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    renderAssistant();
    await screen.findByText('Intro');
    await userEvent.type(screen.getByLabelText('Message to the assistant'), 'one{Enter}');
    await waitFor(() => expect(screen.getByLabelText('Message to the assistant')).toBeDisabled());
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled();
    expect(chat).toHaveBeenCalledTimes(2);
    finish(reply('done'));
    expect(await screen.findByText('done')).toBeInTheDocument();
  });

  it('shows an error and recovers on retry', async () => {
    const chat = vi
      .spyOn(learningPathsApi, 'chatWithAssistant')
      .mockRejectedValueOnce(new ApiError('The learning assistant is not available right now', 503))
      .mockResolvedValueOnce(reply('Welcome back'));
    renderAssistant();
    expect(await screen.findByRole('alert')).toHaveTextContent('not available right now');
    expect(screen.getByLabelText('Message to the assistant')).toBeDisabled();
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Welcome back')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(chat).toHaveBeenCalledTimes(2);
  });

  it('is a region labelled by its title', async () => {
    vi.spyOn(learningPathsApi, 'chatWithAssistant').mockResolvedValue(reply('Intro'));
    renderAssistant();
    expect(screen.getByRole('region', { name: 'AI Learning Assistant' })).toBeInTheDocument();
    await screen.findByText('Intro');
  });
});
