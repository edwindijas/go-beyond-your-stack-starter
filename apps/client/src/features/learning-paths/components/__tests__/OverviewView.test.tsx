import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import { overviewFixture } from '../../schemas/__tests__/testdata/overviewFixtures';
import { OverviewView } from '../OverviewView';

vi.mock('../../api/learningPathsApi', () => ({ learningPathsApi: { chatAboutPath: vi.fn() } }));
const chat = vi.mocked(learningPathsApi.chatAboutPath);

const setViewport = (desktop: boolean) =>
  vi.stubGlobal(
    'matchMedia',
    vi.fn().mockImplementation((query: string) => ({
      matches: desktop,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  );

const renderView = (overview = overviewFixture) =>
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter>
          <OverviewView overview={overview} onAction={vi.fn()} onReview={vi.fn()} />
        </MemoryRouter>
      </QueryClientProvider>
    </ThemeProvider>,
  );

beforeEach(() => {
  chat.mockReset();
  chat.mockResolvedValue({ role: 'assistant', content: 'You know Python already.' });
});
afterEach(() => vi.unstubAllGlobals());

describe('OverviewView', () => {
  it('opens the assistant on desktop, which summarises the path, and collapses it', async () => {
    setViewport(true);
    renderView();
    expect(await screen.findByText('You know Python already.')).toBeInTheDocument();
    expect(chat).toHaveBeenCalledWith(2, []);
    await userEvent.click(screen.getByRole('button', { name: 'Collapse' }));
    expect(screen.getByRole('button', { name: 'Ask the AI assistant' })).toBeInTheDocument();
  });

  it('keeps the assistant closed on mobile until the learner asks, then opens a drawer', async () => {
    setViewport(false);
    renderView();
    expect(chat).not.toHaveBeenCalled();
    expect(screen.queryByTestId('assistant-backdrop')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Ask the AI assistant' }));
    expect(await screen.findByText('You know Python already.')).toBeInTheDocument();
    expect(screen.getByTestId('assistant-backdrop')).toBeInTheDocument();
  });

  it('keeps the conversation when the assistant is collapsed and opened again', async () => {
    setViewport(true);
    renderView();
    await screen.findByText('You know Python already.');
    await userEvent.click(screen.getByRole('button', { name: 'Collapse' }));
    await userEvent.click(screen.getByRole('button', { name: 'Ask the AI assistant' }));
    expect(screen.getByText('You know Python already.')).toBeInTheDocument();
    expect(chat).toHaveBeenCalledTimes(1);
  });

  it('shows the plan, the progress and the analysis below it', () => {
    setViewport(false);
    renderView();
    expect(screen.getByText('Learning tasks').nextSibling).toHaveTextContent('4');
    expect(screen.getByRole('progressbar')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Continue Learning' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Your Skill Analysis' })).toBeInTheDocument();
  });

  it('shows no start button and no progress when every skill is covered', () => {
    setViewport(false);
    renderView({
      ...overviewFixture,
      path: null,
      action: 'start',
      stage: 'not_started',
      progress: {
        ...overviewFixture.progress,
        total_tasks: 0,
        completed_tasks: 0,
        remaining_tasks: 0,
      },
      analysis: {
        ...overviewFixture.analysis,
        adapt: [],
        new: [],
        summary: { covered: 1, adapt: 0, new: 0, total: 1 },
        complete: true,
      },
    });
    expect(screen.queryByRole('button', { name: 'Start Learning' })).not.toBeInTheDocument();
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
    expect(screen.getAllByText(/no learning tasks are required/i).length).toBeGreaterThan(0);
  });
});
