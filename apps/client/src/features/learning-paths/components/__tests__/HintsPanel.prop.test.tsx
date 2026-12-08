// Feature: task-workspace-redesign, Property 9: Hints reveal only what was asked
// Validates: Requirements 8.3, 8.4, 8.5
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import fc from 'fast-check';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, it } from 'vitest';
import { theme } from '@/theme';
import { HintsPanel } from '../HintsPanel';

afterEach(cleanup);

const renderPanel = (hints: string[]) =>
  render(
    <ThemeProvider theme={theme}>
      <HintsPanel hints={hints} />
    </ThemeProvider>,
  );

// Each text is wrapped as "[i|word]", so no text is a substring of another.
const hintsArb = fc
  .array(fc.stringMatching(/^[a-z0-9]{1,12}$/), { minLength: 1, maxLength: 8 })
  .map((words) => words.map((word, i) => `[${i}|${word}]`));

const visible = (hints: string[]) =>
  hints.map((_, i) => i).filter((i) => screen.queryByText(hints[i]) !== null);

describe('HintsPanel property: hints reveal only what was asked', () => {
  it('shows exactly the revealed hints, and every hint after Show all hints', () => {
    fc.assert(
      fc.property(
        hintsArb,
        fc.array(fc.nat(), { maxLength: 12 }),
        fc.boolean(),
        (hints, picks, showAll) => {
          const { unmount } = renderPanel(hints);
          try {
            if (visible(hints).length !== 0) return false;

            const revealed = new Set<number>();
            for (const pick of picks) {
              const index = pick % hints.length;
              act(() => {
                fireEvent.click(screen.getByRole('button', { name: `Hint ${index + 1}` }));
              });
              revealed.add(index);
              const shown = visible(hints);
              if (shown.length !== revealed.size || !shown.every((i) => revealed.has(i))) {
                return false;
              }
            }

            if (showAll) {
              act(() => {
                fireEvent.click(screen.getByRole('button', { name: 'Show all hints' }));
              });
              return visible(hints).length === hints.length;
            }
            return true;
          } finally {
            unmount();
          }
        },
      ),
      { numRuns: 100 },
    );
  });
});
