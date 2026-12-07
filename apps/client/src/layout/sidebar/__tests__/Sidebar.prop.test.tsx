import { cleanup, render, within } from '@testing-library/react';
import fc from 'fast-check';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { navEntries } from '../navigation';
import { Sidebar } from '../Sidebar';

const navRoutes = navEntries.map((entry) => entry.to);

const segment = fc.stringMatching(/^[a-z0-9-]{1,8}$/);
const arbitraryPath = fc
  .array(segment, { minLength: 1, maxLength: 4 })
  .map((segments) => `/${segments.join('/')}`);

const nestedPath = fc
  .tuple(fc.constantFrom(...navRoutes), fc.array(segment, { minLength: 1, maxLength: 2 }))
  .map(([route, rest]) => `${route}/${rest.join('/')}`);

const settingsPath = fc
  .constantFrom('/settings/profile', '/settings/skills', '/settings/account', '/settings')
  .map((p) => p);

const pathnames = fc.oneof(
  fc.constantFrom(...navRoutes),
  nestedPath,
  settingsPath,
  arbitraryPath,
  fc.constant('/'),
);

afterEach(cleanup);

describe('Sidebar properties', () => {
  // Feature: deepdive-sidebar-shell, Property 1: Active navigation matches the location exactly
  // **Validates: Requirements 4.1, 4.2, 4.3**
  it('marks a nav item current iff its route equals the pathname', () => {
    fc.assert(
      fc.property(pathnames, (pathname) => {
        const { container, unmount } = render(
          <ThemeProvider theme={theme}>
            <MemoryRouter initialEntries={[pathname]}>
              <Sidebar user={{ name: 'Ada Lovelace', initials: 'AL' }} onLogout={() => undefined} />
            </MemoryRouter>
          </ThemeProvider>,
        );
        const nav = within(container).getByRole('navigation', { name: 'Main' });
        const links = within(nav).getAllByRole('link');
        expect(links).toHaveLength(navRoutes.length);

        for (const link of links) {
          const isCurrent = link.getAttribute('aria-current') === 'page';
          expect(isCurrent).toBe(link.getAttribute('href') === pathname);
        }
        const activeCount = links.filter((l) => l.getAttribute('aria-current') === 'page').length;
        expect(activeCount).toBe(navRoutes.includes(pathname) ? 1 : 0);
        unmount();
      }),
      { numRuns: 100 },
    );
  });
});
