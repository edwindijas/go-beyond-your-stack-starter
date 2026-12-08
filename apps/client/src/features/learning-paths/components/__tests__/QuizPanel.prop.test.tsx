import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import * as fc from 'fast-check';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import { QuizPanel } from '../QuizPanel';

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

/** Feature: task-solving-verification, Property 13: Quiz panel keeps a single selection and submits it */
describe('QuizPanel property', () => {
  it('**Validates: Requirements 8.4, 8.6** keeps one selection and submits the last clicked option', async () => {
    await fc.assert(
      fc
        .asyncProperty(
          fc.integer({ min: 2, max: 6 }).chain((n) =>
            fc.record({
              n: fc.constant(n),
              clicks: fc.array(fc.integer({ min: 0, max: n - 1 }), { minLength: 1, maxLength: 8 }),
            }),
          ),
          async ({ n, clicks }) => {
            const options = Array.from({ length: n }, (_, i) => ({
              id: `opt${i}`,
              code: `code-${i}`,
            }));
            vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue({
              question: 'Which one?',
              options,
            });
            const submitSpy = vi
              .spyOn(learningPathsApi, 'submitAnswer')
              .mockResolvedValue({ correct: false, explanation: 'no', task: null });
            const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
            render(
              <QueryClientProvider client={client}>
                <ThemeProvider theme={theme}>
                  <MemoryRouter>
                    <QuizPanel pathId={4} taskId={7} nextTaskId={8} completed={false} />
                  </MemoryRouter>
                </ThemeProvider>
              </QueryClientProvider>,
            );
            const radios = await screen.findAllByRole('radio');
            expect(radios).toHaveLength(n);
            for (const index of clicks) {
              await userEvent.click(radios[index]);
              const checked = screen
                .getAllByRole('radio')
                .filter((r) => (r as HTMLInputElement).checked);
              expect(checked).toHaveLength(1);
            }
            const last = clicks[clicks.length - 1];
            expect(radios[last]).toBeChecked();
            await userEvent.click(screen.getByRole('button', { name: 'Submit Answer' }));
            await waitFor(() => expect(submitSpy).toHaveBeenCalledTimes(1));
            expect(submitSpy.mock.calls[0].slice(0, 3)).toEqual([4, 7, `opt${last}`]);
            cleanup();
            vi.restoreAllMocks();
          },
        )
        .beforeEach(() => cleanup()),
      { numRuns: 100 },
    );
  }, 120_000);
});
