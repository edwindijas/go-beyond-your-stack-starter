import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { SettingsLayout } from '../SettingsLayout';

const renderAt = (path: string) => {
  const router = createMemoryRouter(
    [
      {
        Component: SettingsLayout,
        children: [
          { path: 'settings/profile', element: <p>profile page</p> },
          { path: 'settings/account', element: <p>account page</p> },
        ],
      },
    ],
    { initialEntries: [path] },
  );
  render(
    <ThemeProvider theme={theme}>
      <RouterProvider router={router} />
    </ThemeProvider>,
  );
};

describe('SettingsLayout', () => {
  it('renders the groups and links', () => {
    renderAt('/settings/profile');
    const nav = screen.getByRole('navigation', { name: 'Settings' });
    expect(nav).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Profile' })).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Account Settings' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Personal Information' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Skills' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Change Password' })).toBeInTheDocument();
  });

  it('marks the current section and shows the page in the content area', () => {
    renderAt('/settings/profile');
    expect(screen.getByText('profile page')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Personal Information' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(screen.getByRole('link', { name: 'Skills' })).not.toHaveAttribute('aria-current');
  });

  it('moves the active state to Skills and switches pages without a reload', async () => {
    renderAt('/settings/profile');
    await userEvent.click(screen.getByRole('link', { name: 'Skills' }));
    expect(screen.getByRole('link', { name: 'Skills' })).toHaveAttribute('aria-current', 'page');
    await userEvent.click(screen.getByRole('link', { name: 'Change Password' }));
    expect(screen.getByText('account page')).toBeInTheDocument();
    expect(screen.queryByText('profile page')).toBeNull();
    expect(screen.getByRole('link', { name: 'Change Password' })).toHaveAttribute(
      'aria-current',
      'page',
    );
  });
});
