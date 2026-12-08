import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import fc from 'fast-check';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { skillGapApi } from '../../api/skillGapApi';
import { gapAnalysisSchema, type GapAnalysis } from '../../schemas/skillGapSchemas';
import { skillGapRoutes } from '../../skill-gap.routes';

vi.mock('../../api/skillGapApi', () => ({
  skillGapApi: { getGapAnalysis: vi.fn(), listTargetSkills: vi.fn() },
}));

const api = vi.mocked(skillGapApi);

// Counts are independent on purpose: the page must show them as received, not recount.
const countsArb = fc.record({
  total: fc.nat(100000),
  new: fc.nat(100000),
  adapt_and_fill_gaps: fc.nat(100000),
  ignore: fc.nat(100000),
});

const conceptArb = fc.record({
  id: fc.integer({ min: 1, max: 1000 }),
  name: fc.constant('Some concept'),
  description: fc.constant('A description'),
  level: fc.constantFrom('basic' as const, 'intermediate' as const, 'advanced' as const),
  category: fc.constant('core'),
  parent_id: fc.constant(null),
  learning_status: fc.constantFrom(
    'new' as const,
    'adapt_and_fill_gaps' as const,
    'ignore' as const,
  ),
  explanation: fc.constant('An explanation'),
  source: fc.constant(null),
});

const analysisArb: fc.Arbitrary<GapAnalysis> = fc.record({
  target_skill: fc.constant({ id: 2, name: 'Go', language: 'go' }),
  summary: countsArb,
  levels: fc.record({ basic: countsArb, intermediate: countsArb, advanced: countsArb }),
  // At least one concept, otherwise the page shows the empty state instead of counts.
  concepts: fc.array(conceptArb, { minLength: 1, maxLength: 5 }),
});

const renderPage = () => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(skillGapRoutes, { initialEntries: ['/skill-gap?target=2'] });
  return render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
};

describe('SkillGapPage displayed counts (property)', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    api.listTargetSkills.mockResolvedValue([{ id: 2, name: 'Go', type: 'language' }]);
  });

  /** **Validates: Requirements 11.3** */
  it('Property 12: shows summary and per-level counts exactly as received', async () => {
    await fc.assert(
      fc.asyncProperty(analysisArb, async (response) => {
        expect(gapAnalysisSchema.safeParse(response).success).toBe(true);
        api.getGapAnalysis.mockResolvedValue(response);

        const { unmount } = renderPage();
        try {
          const summary = await screen.findByLabelText('Gap summary');
          const valueOf = (testId: string) => within(summary).getByTestId(testId).textContent ?? '';

          const exact = (testId: string, label: string, value: number) =>
            expect(valueOf(testId)).toBe(`${label}${value}`);
          exact('summary-total', 'Total concepts', response.summary.total);
          exact('summary-new', 'New', response.summary.new);
          exact('summary-adapt', 'Adapt and fill gaps', response.summary.adapt_and_fill_gaps);
          exact('summary-ignore', 'Applicable knowledge', response.summary.ignore);
          exact('summary-level-basic', 'Basic', response.levels.basic.new);
          exact('summary-level-intermediate', 'Intermediate', response.levels.intermediate.new);
          exact('summary-level-advanced', 'Advanced', response.levels.advanced.new);

          const titles = {
            basic: 'Basic',
            intermediate: 'Intermediate',
            advanced: 'Advanced',
          } as const;
          for (const level of ['basic', 'intermediate', 'advanced'] as const) {
            const toggle = screen.getByRole('button', { name: new RegExp(`^${titles[level]}`) });
            const c = response.levels[level];
            expect(within(toggle).getByText(`Total: ${c.total}`)).toBeInTheDocument();
            expect(within(toggle).getByText(`New: ${c.new}`)).toBeInTheDocument();
            expect(
              within(toggle).getByText(`Adapt and fill gaps: ${c.adapt_and_fill_gaps}`),
            ).toBeInTheDocument();
            expect(within(toggle).getByText(`Ignore: ${c.ignore}`)).toBeInTheDocument();
          }
        } finally {
          unmount();
        }
      }),
      { numRuns: 25 },
    );
  }, 60000);
});
