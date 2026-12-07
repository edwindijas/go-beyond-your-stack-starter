import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import fc from 'fast-check';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, it } from 'vitest';
import { theme } from '@/theme';
import { UserMenu } from '../UserMenu';

afterEach(cleanup);

describe('UserMenu properties', () => {
  // Feature: deepdive-sidebar-shell, Property 4: Menu open state follows trigger activations
  // **Validates: Requirements 5.6, 6.1, 6.2**
  it('is open iff the number of trigger activations is odd, with matching aria-expanded', () => {
    fc.assert(
      fc.property(fc.integer({ min: 0, max: 12 }), (n) => {
        const { unmount } = render(
          <ThemeProvider theme={theme}>
            <MemoryRouter>
              <UserMenu name="Ada Lovelace" initials="AL" onLogout={() => {}} />
            </MemoryRouter>
          </ThemeProvider>,
        );
        try {
          const trigger = screen.getByRole('button', { name: /Ada Lovelace/ });
          for (let i = 1; i <= n; i += 1) {
            fireEvent.click(trigger);
            const expectOpen = i % 2 === 1;
            if (trigger.getAttribute('aria-expanded') !== String(expectOpen)) return false;
            if ((screen.queryByRole('menu') !== null) !== expectOpen) return false;
          }
          return (
            trigger.getAttribute('aria-expanded') === String(n % 2 === 1) &&
            (screen.queryByRole('menu') !== null) === (n % 2 === 1)
          );
        } finally {
          unmount();
        }
      }),
      { numRuns: 100 },
    );
  });
});
