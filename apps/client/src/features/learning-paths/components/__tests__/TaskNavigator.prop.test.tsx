import { cleanup, render, screen } from '@testing-library/react';
import * as fc from 'fast-check';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { TaskNavigator } from '../TaskNavigator';

afterEach(cleanup);

const access = fc.constantFrom('completed', 'current', 'locked' as const);
const title = fc.option(fc.stringMatching(/^[A-Za-z][A-Za-z ]{0,15}[A-Za-z]$/), { nil: null });
const neighbour = (minId: number) =>
  fc.record({ id: fc.integer({ min: minId, max: minId + 999 }), title, access });

/**
 * Feature: task-workspace-redesign, Property 7: Navigator links follow access
 * Validates: Requirements 5.2, 5.3, 5.4
 */
describe('TaskNavigator property', () => {
  it('links to next iff not locked, and always links to an existing previous', () => {
    fc.assert(
      fc.property(
        fc.option(neighbour(1), { nil: null }),
        fc.option(neighbour(2000), { nil: null }),
        (previous, next) => {
          render(
            <ThemeProvider theme={theme}>
              <MemoryRouter>
                <TaskNavigator
                  userPathId={3}
                  previous={previous}
                  next={next}
                  position={{ index: 2, total: 5 }}
                />
              </MemoryRouter>
            </ThemeProvider>,
          );
          const hrefs = screen.queryAllByRole('link').map((a) => a.getAttribute('href'));
          const href = (id: number) => `/learning-path/user/3/task/${id}`;

          if (previous) expect(hrefs).toContain(href(previous.id));
          const nextLinked = next !== null && next.access !== 'locked';
          if (next) expect(hrefs.includes(href(next.id))).toBe(nextLinked);
          expect(hrefs).toHaveLength((previous ? 1 : 0) + (nextLinked ? 1 : 0));
          cleanup();
        },
      ),
      { numRuns: 100 },
    );
  });
});
