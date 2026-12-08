import { cleanup, render, screen } from '@testing-library/react';
import * as fc from 'fast-check';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, it } from 'vitest';
import { expect } from 'vitest';
import { theme } from '@/theme';
import { VerificationPanel } from '../VerificationPanel';

afterEach(cleanup);

const texts = fc.array(fc.string({ minLength: 1, maxLength: 20 }), { maxLength: 4 });

/** Feature: task-workspace-redesign, Property 17: Verification result round trip */
describe('VerificationPanel property', () => {
  it('**Validates: Requirements 17.1, 17.4, 17.5** renders each non-empty list and omits each empty one', () => {
    fc.assert(
      fc.property(
        fc.record({
          status: fc.constantFrom('pending', 'verified', 'rejected'),
          outcome_achieved: fc.boolean(),
          feedback: fc.string({ maxLength: 30 }),
          strengths: texts,
          improvements: texts,
          suggestions: texts,
          recommendations: texts,
        }),
        (result) => {
          const { unmount } = render(
            <ThemeProvider theme={theme}>
              <VerificationPanel result={result} />
            </ThemeProvider>,
          );
          for (const key of [
            'strengths',
            'improvements',
            'suggestions',
            'recommendations',
          ] as const) {
            const section = screen.queryByTestId(`verification-${key}`);
            if (result[key].length > 0) {
              expect(section).not.toBeNull();
              expect(section?.querySelectorAll('li')).toHaveLength(result[key].length);
            } else {
              expect(section).toBeNull();
            }
          }
          unmount();
        },
      ),
      { numRuns: 100 },
    );
  });
});
