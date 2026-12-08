import { fireEvent, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { AppShell } from '../AppShell';

const renderShell = () =>
  render(
    <ThemeProvider theme={theme}>
      <MemoryRouter initialEntries={['/dashboard']}>
        <Routes>
          <Route
            element={
              <AppShell user={{ name: 'Ada Lovelace', initials: 'AL' }} onLogout={vi.fn()} />
            }
          >
            <Route path="/dashboard" element={<p>dashboard page</p>} />
            <Route path="/learning-paths" element={<p>paths page</p>} />
          </Route>
        </Routes>
      </MemoryRouter>
    </ThemeProvider>,
  );

// The top bar is display:none outside the narrow media query, so query hidden elements.
const getToggle = () => screen.getByRole('button', { name: /navigation$/i, hidden: true });

describe('AppShell drawer', () => {
  it('renders the routed content through the outlet', () => {
    renderShell();
    expect(screen.getByText('dashboard page')).toBeInTheDocument();
  });

  it('toggle has an aria-label, aria-expanded=false and aria-controls pointing at the sidebar', () => {
    renderShell();
    const toggle = screen.getByRole('button', { name: 'Open navigation', hidden: true });
    expect(toggle).toHaveAttribute('aria-expanded', 'false');
    const controlsId = toggle.getAttribute('aria-controls');
    expect(controlsId).toBeTruthy();
    expect(document.getElementById(controlsId!)).toBe(screen.getByRole('complementary'));
  });

  it('toggle opens and closes the drawer', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.click(getToggle());
    expect(screen.getByRole('button', { name: 'Close navigation', hidden: true })).toHaveAttribute(
      'aria-expanded',
      'true',
    );
    await user.click(getToggle());
    expect(screen.getByRole('button', { name: 'Open navigation', hidden: true })).toHaveAttribute(
      'aria-expanded',
      'false',
    );
  });

  it('shows the backdrop only while open and closes on backdrop click', async () => {
    const user = userEvent.setup();
    renderShell();
    expect(screen.queryByTestId('drawer-backdrop')).not.toBeInTheDocument();
    await user.click(getToggle());
    await user.click(screen.getByTestId('drawer-backdrop'));
    expect(screen.queryByTestId('drawer-backdrop')).not.toBeInTheDocument();
    expect(getToggle()).toHaveAttribute('aria-expanded', 'false');
  });

  it('Escape closes the drawer and returns focus to the toggle', async () => {
    // jsdom does not focus display:none elements, and the top bar is hidden above the narrow breakpoint.
    const style = document.createElement('style');
    style.textContent = 'header { display: flex !important; }';
    document.head.append(style);
    const user = userEvent.setup();
    renderShell();
    await user.click(getToggle());
    const link = within(screen.getByRole('navigation', { name: 'Main' })).getByRole('link', {
      name: 'Learning Paths',
    });
    link.focus();
    await user.keyboard('{Escape}');
    expect(getToggle()).toHaveAttribute('aria-expanded', 'false');
    expect(getToggle()).toHaveFocus();
    style.remove();
  });

  it('Escape with the user menu open closes only the menu', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.click(getToggle());
    await user.click(screen.getByRole('button', { name: /Ada Lovelace/ }));
    expect(screen.getByRole('menu')).toBeInTheDocument();
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(getToggle()).toHaveAttribute('aria-expanded', 'true');
    await user.keyboard('{Escape}');
    expect(getToggle()).toHaveAttribute('aria-expanded', 'false');
  });

  it('selecting a nav item closes the drawer', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.click(getToggle());
    await user.click(
      within(screen.getByRole('navigation', { name: 'Main' })).getByRole('link', {
        name: 'Learning Paths',
      }),
    );
    expect(screen.getByText('paths page')).toBeInTheDocument();
    expect(getToggle()).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByTestId('drawer-backdrop')).not.toBeInTheDocument();
  });

  it('ignores Escape while the drawer is closed', () => {
    renderShell();
    fireEvent.keyDown(getToggle(), { key: 'Escape' });
    expect(getToggle()).toHaveAttribute('aria-expanded', 'false');
  });
});
