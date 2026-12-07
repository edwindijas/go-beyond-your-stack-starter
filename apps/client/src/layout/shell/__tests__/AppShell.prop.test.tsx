import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import fc from 'fast-check';
import { MemoryRouter, Route, Routes, useNavigate } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { AppShell } from '../AppShell';

const scaffoldRoutes = [
  '/dashboard',
  '/skills',
  '/learning-paths',
  '/assessments',
  '/progress',
  '/settings/profile',
  '/settings/skills',
  '/settings/account',
] as const;

const GoTo = ({ to }: { to: string }) => {
  const navigate = useNavigate();
  return (
    <button type="button" onClick={() => navigate(to)}>
      go
    </button>
  );
};

const routeAndStart = fc
  .constantFrom(...scaffoldRoutes)
  .chain((target) =>
    fc
      .constantFrom(...scaffoldRoutes.filter((r) => r !== target))
      .map((start) => ({ target, start })),
  );

afterEach(cleanup);

describe('AppShell properties', () => {
  // Feature: deepdive-sidebar-shell, Property 6: Location change closes the drawer
  // **Validates: Requirements 9.10**
  it('closes the drawer when the location changes to a scaffold route', () => {
    fc.assert(
      fc.property(routeAndStart, ({ target, start }) => {
        const { unmount } = render(
          <ThemeProvider theme={theme}>
            <MemoryRouter initialEntries={[start]}>
              <Routes>
                <Route
                  element={
                    <AppShell
                      user={{ name: 'Ada Lovelace', initials: 'AL' }}
                      onLogout={() => undefined}
                    />
                  }
                >
                  <Route path="*" element={<GoTo to={target} />} />
                </Route>
              </Routes>
            </MemoryRouter>
          </ThemeProvider>,
        );

        const toggle = screen.getByRole('button', { name: 'Open navigation', hidden: true });
        fireEvent.click(toggle);
        expect(toggle.getAttribute('aria-expanded')).toBe('true');
        expect(screen.getByTestId('drawer-backdrop')).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'go' }));

        const after = screen.getByRole('button', { name: 'Open navigation', hidden: true });
        expect(after.getAttribute('aria-expanded')).toBe('false');
        expect(screen.queryByTestId('drawer-backdrop')).toBeNull();
        unmount();
      }),
      { numRuns: 100 },
    );
  });
});
