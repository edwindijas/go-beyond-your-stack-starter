import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { describe, expect, it } from 'vitest';
import { settingsRoutes } from '../settings.routes';
const Target = () => <h1>Profile target</h1>;
describe('settingsRoutes', () => {
  it('redirects /settings/skills to /settings/profile  with replace', async () => {
    const router = createMemoryRouter(
      [...settingsRoutes, { path: 'settings/profile', element: <Target /> }],
      { initialEntries: ['/dashboard', '/settings/skills'], initialIndex: 1 },
    );
    render(<RouterProvider router={router} />);
    expect(await screen.findByRole('heading', { name: 'Profile target' })).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/settings/profile');
    expect(router.state.historyAction).toBe('REPLACE');
  });
  it('does not define a settings/profile route', () => {
    expect(settingsRoutes.map((r) => r.path)).not.toContain('settings/profile');
  });
});
