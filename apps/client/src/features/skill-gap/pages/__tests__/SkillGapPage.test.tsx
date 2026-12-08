import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { skillGapApi } from '../../api/skillGapApi';
import type { GapAnalysis } from '../../schemas/skillGapSchemas';
import { skillGapRoutes } from '../../skill-gap.routes';

vi.mock('../../api/skillGapApi', () => ({
  skillGapApi: { getGapAnalysis: vi.fn(), listTargetSkills: vi.fn() },
}));

const api = vi.mocked(skillGapApi);

const counts = (n: number, a: number, i: number) => ({
  total: n + a + i,
  new: n,
  adapt_and_fill_gaps: a,
  ignore: i,
});

const concept = (
  id: number,
  level: 'basic' | 'intermediate' | 'advanced',
  status: 'new' | 'adapt_and_fill_gaps' | 'ignore',
) => ({
  id,
  name: `Concept ${id}`,
  description: `Description ${id}`,
  level,
  category: 'core',
  parent_id: null,
  learning_status: status,
  explanation: `Explanation ${id}`,
  source: null,
});

const analysis = (concepts: GapAnalysis['concepts']): GapAnalysis => ({
  target_skill: { id: 2, name: 'Go', language: 'go' },
  summary: counts(7, 5, 3),
  levels: {
    basic: counts(0, 0, 1),
    intermediate: counts(4, 3, 1),
    advanced: counts(3, 2, 1),
  },
  concepts,
});

const renderAt = (url: string) => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(skillGapRoutes, { initialEntries: [url] });
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return router;
};

describe('SkillGapPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    api.listTargetSkills.mockResolvedValue([
      { id: 1, name: 'JavaScript', type: 'language' },
      { id: 2, name: 'Go', type: 'language' },
    ]);
    api.getGapAnalysis.mockResolvedValue(
      analysis([concept(10, 'basic', 'ignore'), concept(11, 'intermediate', 'new')]),
    );
  });

  it('asks for a target and requests nothing when none is selected', async () => {
    renderAt('/skill-gap');
    expect(await screen.findByText('Select a target skill to see your gap.')).toBeInTheDocument();
    expect(api.getGapAnalysis).not.toHaveBeenCalled();
  });

  it('sets the URL and requests the analysis when a skill is selected', async () => {
    const user = userEvent.setup();
    const router = renderAt('/skill-gap');
    const select = await screen.findByLabelText('Target skill');
    await screen.findByRole('option', { name: 'Go' });
    await user.selectOptions(select, 'Go');

    await waitFor(() => expect(router.state.location.search).toBe('?target=2'));
    await waitFor(() => expect(api.getGapAnalysis).toHaveBeenCalledWith(2));
    expect(await screen.findByLabelText('Gap summary')).toBeInTheDocument();
  });

  it('reads the target from the URL', async () => {
    renderAt('/skill-gap?target=2');
    await waitFor(() => expect(api.getGapAnalysis).toHaveBeenCalledWith(2));
  });

  it('ignores an invalid target in the URL', async () => {
    renderAt('/skill-gap?target=abc');
    expect(await screen.findByText('Select a target skill to see your gap.')).toBeInTheDocument();
    expect(api.getGapAnalysis).not.toHaveBeenCalled();
  });

  it('shows the counts from the response', async () => {
    renderAt('/skill-gap?target=2');
    const summary = await screen.findByLabelText('Gap summary');
    expect(within(summary).getByTestId('summary-total')).toHaveTextContent('15');
    expect(within(summary).getByTestId('summary-new')).toHaveTextContent('7');
    expect(within(summary).getByTestId('summary-adapt')).toHaveTextContent('5');
    expect(within(summary).getByTestId('summary-ignore')).toHaveTextContent('3');
    expect(within(summary).getByTestId('summary-level-intermediate')).toHaveTextContent('4');
    expect(within(summary).getByTestId('summary-level-advanced')).toHaveTextContent('3');
  });

  it('expands only the first section with a new or adapt concept', async () => {
    renderAt('/skill-gap?target=2');
    await screen.findByLabelText('Gap summary');
    const toggles = screen.getAllByRole('button', { expanded: false });
    expect(screen.getByRole('button', { name: /^Basic/ })).toHaveAttribute(
      'aria-expanded',
      'false',
    );
    expect(screen.getByRole('button', { name: /^Intermediate/ })).toHaveAttribute(
      'aria-expanded',
      'true',
    );
    expect(screen.getByRole('button', { name: /^Advanced/ })).toHaveAttribute(
      'aria-expanded',
      'false',
    );
    expect(toggles.length).toBeGreaterThan(0);
    expect(screen.getByText('Concept 11')).toBeInTheDocument();
  });

  it('shows the empty state when there are no concepts', async () => {
    api.getGapAnalysis.mockResolvedValue(analysis([]));
    renderAt('/skill-gap?target=2');
    expect(await screen.findByText('No concepts to show for this skill.')).toBeInTheDocument();
  });

  it('shows an error with retry', async () => {
    const user = userEvent.setup();
    api.getGapAnalysis.mockRejectedValueOnce(new Error('boom'));
    renderAt('/skill-gap?target=2');
    await user.click(await screen.findByRole('button', { name: 'Retry' }));
    expect(await screen.findByLabelText('Gap summary')).toBeInTheDocument();
    expect(api.getGapAnalysis).toHaveBeenCalledTimes(2);
  });
});
